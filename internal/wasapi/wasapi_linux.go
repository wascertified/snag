//go:build linux

package wasapi

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"os/exec"
	"strings"
)

type Device struct {
	ID        string `json:"id"`
	Name      string `json:"name"`
	IsDefault bool   `json:"isDefault"`
}

type Format struct {
	SampleFmt  string
	SampleRate int
	Channels   int
}

type Capture struct {
	Format Format
	cmd    *exec.Cmd
	stdout io.ReadCloser
	out    func([]byte)
	ctx    context.Context
}

type pactlEntry struct {
	Name        string `json:"name"`
	Description string `json:"description"`
}

func List(capture bool) ([]Device, error) {
	pactl, err := exec.LookPath("pactl")
	if err != nil {
		return nil, err
	}
	kind := "sinks"
	defCmd := "get-default-sink"
	if capture {
		kind = "sources"
		defCmd = "get-default-source"
	}
	defOut, _ := exec.Command(pactl, defCmd).Output()
	defName := strings.TrimSpace(string(defOut))

	raw, err := exec.Command(pactl, "-f", "json", "list", kind).Output()
	if err != nil {
		return nil, err
	}
	var entries []pactlEntry
	if err := json.Unmarshal(raw, &entries); err != nil {
		return nil, err
	}
	var out []Device
	for _, e := range entries {
		if capture && strings.HasSuffix(e.Name, ".monitor") {
			continue
		}
		name := e.Description
		if name == "" {
			name = e.Name
		}
		out = append(out, Device{
			ID:        e.Name,
			Name:      name,
			IsDefault: e.Name == defName,
		})
	}
	return out, nil
}

func Open(ctx context.Context, deviceID string, loopback bool, out func([]byte)) (*Capture, error) {
	parec, err := exec.LookPath("parec")
	if err != nil {
		return nil, errors.New("parec not found (install pulseaudio-utils)")
	}
	dev := deviceID
	if loopback {
		if dev == "" {
			dev = "@DEFAULT_MONITOR@"
		} else if !strings.HasSuffix(dev, ".monitor") {
			dev += ".monitor"
		}
	} else if dev == "" {
		dev = "@DEFAULT_SOURCE@"
	}
	cmd := exec.CommandContext(ctx, parec,
		"--device="+dev,
		"--format=float32le",
		"--rate=48000",
		"--channels=2",
		"--latency-msec=40",
	)
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		return nil, err
	}
	if err := cmd.Start(); err != nil {
		return nil, err
	}
	return &Capture{
		Format: Format{SampleFmt: "f32le", SampleRate: 48000, Channels: 2},
		cmd:    cmd,
		stdout: stdout,
		out:    out,
		ctx:    ctx,
	}, nil
}

func OpenProcess(ctx context.Context, pid int, include bool, out func([]byte)) (*Capture, error) {
	return nil, errors.New("per-app audio splitting is not supported on Linux yet")
}

func (c *Capture) Start() {
	go func() {
		defer c.cmd.Wait()
		buf := make([]byte, 15360) // 40ms at 48kHz stereo f32le
		for {
			n, err := c.stdout.Read(buf)
			if n > 0 && c.out != nil {
				pkt := make([]byte, n)
				copy(pkt, buf[:n])
				c.out(pkt)
			}
			if err != nil {
				return
			}
		}
	}()
}
