//go:build linux

package main

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"

	"snag/internal/ffmpeg"
	"snag/internal/winapi"
)

func captureScreenshot(ctx context.Context, ffmpegBin string, monIdx int, out string) error {
	if p, err := exec.LookPath("spectacle"); err == nil {
		if exec.CommandContext(ctx, p, "-b", "-n", "-o", out).Run() == nil {
			return nil
		}
	}
	if p, err := exec.LookPath("grim"); err == nil {
		if exec.CommandContext(ctx, p, out).Run() == nil {
			return nil
		}
	}
	if p, err := exec.LookPath("gnome-screenshot"); err == nil {
		if exec.CommandContext(ctx, p, "-f", out).Run() == nil {
			return nil
		}
	}
	if ffmpegBin != "" && os.Getenv("DISPLAY") != "" {
		m := winapi.MonitorAt(monIdx)
		disp := os.Getenv("DISPLAY")
		return ffmpeg.Run(ctx, ffmpegBin, "-hide_banner", "-loglevel", "error", "-nostdin", "-y",
			"-f", "x11grab", "-video_size", fmt.Sprintf("%dx%d", m.Width, m.Height),
			"-i", fmt.Sprintf("%s+%d,%d", disp, m.Left, m.Top), "-frames:v", "1", out)
	}
	return errors.New("no screenshot tool available (install spectacle or grim)")
}
