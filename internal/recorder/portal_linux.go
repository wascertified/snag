//go:build linux

package recorder

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"

	"github.com/godbus/dbus/v5"
)

const (
	portalBus  = "org.freedesktop.portal.Desktop"
	portalPath = dbus.ObjectPath("/org/freedesktop/portal/desktop")
	scIface    = "org.freedesktop.portal.ScreenCast"
	reqIface   = "org.freedesktop.portal.Request"
)

var portalSeq atomic.Uint64

type portalStream struct {
	SessionPath dbus.ObjectPath
	NodeID      uint32
	Width       int
	Height      int
	PWFile      *os.File
	conn        *dbus.Conn
}

func (p *portalStream) Close() {
	if p == nil {
		return
	}
	if p.PWFile != nil {
		p.PWFile.Close()
		p.PWFile = nil
	}
	if p.conn != nil && p.SessionPath != "" {
		p.conn.Object(portalBus, p.SessionPath).Call("org.freedesktop.portal.Session.Close", 0)
	}
}

func openPortalStream(ctx context.Context, dataDir string, cursor bool) (*portalStream, error) {
	conn, err := dbus.SessionBus()
	if err != nil {
		return nil, fmt.Errorf("dbus session: %w", err)
	}
	sender := strings.TrimPrefix(conn.Names()[0], ":")
	sender = strings.ReplaceAll(sender, ".", "_")

	nextToken := func(prefix string) string {
		return fmt.Sprintf("%s_%d_%d", prefix, os.Getpid(), portalSeq.Add(1))
	}

	callAndWait := func(method string, args ...any) (map[string]dbus.Variant, error) {
		tok := nextToken("snag")
		reqPath := dbus.ObjectPath(fmt.Sprintf("/org/freedesktop/portal/desktop/request/%s/%s", sender, tok))
		ch := make(chan *dbus.Signal, 4)
		if err := conn.AddMatchSignal(
			dbus.WithMatchInterface(reqIface),
			dbus.WithMatchMember("Response"),
			dbus.WithMatchObjectPath(reqPath),
		); err != nil {
			return nil, err
		}
		defer conn.RemoveMatchSignal(
			dbus.WithMatchInterface(reqIface),
			dbus.WithMatchMember("Response"),
			dbus.WithMatchObjectPath(reqPath),
		)
		conn.Signal(ch)
		defer conn.RemoveSignal(ch)

		// Caller passes options map as last arg; inject handle_token.
		if opts, ok := args[len(args)-1].(map[string]dbus.Variant); ok {
			opts["handle_token"] = dbus.MakeVariant(tok)
		}
		obj := conn.Object(portalBus, portalPath)
		if err := obj.CallWithContext(ctx, scIface+"."+method, 0, args...).Err; err != nil {
			return nil, err
		}
		for {
			select {
			case <-ctx.Done():
				return nil, ctx.Err()
			case sig := <-ch:
				if sig == nil || sig.Path != reqPath {
					continue
				}
				if len(sig.Body) < 2 {
					return nil, errors.New("malformed portal response")
				}
				code, _ := sig.Body[0].(uint32)
				results, _ := sig.Body[1].(map[string]dbus.Variant)
				if code != 0 {
					return nil, fmt.Errorf("screen cast cancelled or denied (code %d)", code)
				}
				return results, nil
			}
		}
	}

	sessTok := nextToken("sess")
	res, err := callAndWait("CreateSession", map[string]dbus.Variant{
		"session_handle_token": dbus.MakeVariant(sessTok),
	})
	if err != nil {
		return nil, fmt.Errorf("portal CreateSession: %w", err)
	}
	sessStr, _ := res["session_handle"].Value().(string)
	if sessStr == "" {
		return nil, errors.New("portal returned empty session_handle")
	}
	sessPath := dbus.ObjectPath(sessStr)
	ps := &portalStream{SessionPath: sessPath, conn: conn}

	cursorMode := uint32(1) // Hidden
	if cursor {
		cursorMode = 2 // Embedded
	}
	selOpts := map[string]dbus.Variant{
		"types":        dbus.MakeVariant(uint32(1)), // Monitor
		"multiple":     dbus.MakeVariant(false),
		"cursor_mode":  dbus.MakeVariant(cursorMode),
		"persist_mode": dbus.MakeVariant(uint32(2)), // Persist until revoked
	}
	tokenFile := filepath.Join(dataDir, "portal-token")
	if b, err := os.ReadFile(tokenFile); err == nil {
		if tok := strings.TrimSpace(string(b)); tok != "" {
			selOpts["restore_token"] = dbus.MakeVariant(tok)
		}
	}
	if _, err := callAndWait("SelectSources", sessPath, selOpts); err != nil {
		ps.Close()
		return nil, fmt.Errorf("portal SelectSources: %w", err)
	}

	startRes, err := callAndWait("Start", sessPath, "", map[string]dbus.Variant{})
	if err != nil {
		ps.Close()
		// Clear potentially stale restore token only on portal rejection, not local cancel.
		if ctx.Err() == nil {
			os.Remove(tokenFile)
		}
		return nil, fmt.Errorf("portal Start: %w", err)
	}
	if tokV, ok := startRes["restore_token"]; ok {
		if tok, ok := tokV.Value().(string); ok && tok != "" {
			os.WriteFile(tokenFile, []byte(tok), 0o600)
		}
	}

	streamsV, ok := startRes["streams"]
	if !ok {
		ps.Close()
		return nil, errors.New("portal returned no streams")
	}
	// streams is a(ua{sv}) -> [][]any or []struct{uint32; map[string]dbus.Variant}
	if rawStreams, ok := streamsV.Value().([][]any); ok && len(rawStreams) > 0 {
		if id, ok := rawStreams[0][0].(uint32); ok {
			ps.NodeID = id
		}
		if props, ok := rawStreams[0][1].(map[string]dbus.Variant); ok {
			if szV, ok := props["size"]; ok {
				if sz, ok := szV.Value().([]any); ok && len(sz) == 2 {
					w, _ := sz[0].(int32)
					h, _ := sz[1].(int32)
					ps.Width, ps.Height = int(w), int(h)
				}
			}
		}
	}
	if ps.NodeID == 0 {
		ps.Close()
		return nil, errors.New("portal returned no PipeWire node ID")
	}

	var fd dbus.UnixFD
	if err := conn.Object(portalBus, portalPath).CallWithContext(
		ctx, scIface+".OpenPipeWireRemote", 0, sessPath, map[string]dbus.Variant{},
	).Store(&fd); err != nil {
		ps.Close()
		return nil, fmt.Errorf("portal OpenPipeWireRemote: %w", err)
	}
	ps.PWFile = os.NewFile(uintptr(fd), "pipewire-remote")
	return ps, nil
}
