//go:build linux

package winapi

import (
	"bytes"
	"errors"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

func CopyText(text string) error {
	if os.Getenv("WAYLAND_DISPLAY") != "" {
		if p, err := exec.LookPath("wl-copy"); err == nil {
			cmd := exec.Command(p)
			cmd.Stdin = strings.NewReader(text)
			return cmd.Run()
		}
	}
	if p, err := exec.LookPath("xclip"); err == nil {
		cmd := exec.Command(p, "-selection", "clipboard")
		cmd.Stdin = strings.NewReader(text)
		return cmd.Run()
	}
	if p, err := exec.LookPath("xsel"); err == nil {
		cmd := exec.Command(p, "--clipboard", "--input")
		cmd.Stdin = strings.NewReader(text)
		return cmd.Run()
	}
	return errors.New("no clipboard tool found (install wl-clipboard or xclip)")
}

func CopyFiles(paths ...string) error {
	var uris []string
	for _, p := range paths {
		if abs, err := filepath.Abs(p); err == nil {
			u := url.URL{Scheme: "file", Path: abs}
			uris = append(uris, u.String())
		}
	}
	if len(uris) == 0 {
		return errors.New("no paths")
	}
	payload := strings.Join(uris, "\n") + "\n"
	if os.Getenv("WAYLAND_DISPLAY") != "" {
		if p, err := exec.LookPath("wl-copy"); err == nil {
			cmd := exec.Command(p, "-t", "text/uri-list")
			cmd.Stdin = bytes.NewBufferString(payload)
			return cmd.Run()
		}
	}
	if p, err := exec.LookPath("xclip"); err == nil {
		cmd := exec.Command(p, "-selection", "clipboard", "-t", "text/uri-list")
		cmd.Stdin = bytes.NewBufferString(payload)
		return cmd.Run()
	}
	return errors.New("no clipboard tool found (install wl-clipboard or xclip)")
}
