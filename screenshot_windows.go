//go:build windows

package main

import (
	"context"
	"fmt"

	"snag/internal/ffmpeg"
	"snag/internal/winapi"
)

func captureScreenshot(ctx context.Context, ffmpegBin string, monIdx int, out string) error {
	if ffmpegBin == "" {
		return fmt.Errorf("FFmpeg is not installed")
	}
	err := ffmpeg.Run(ctx, ffmpegBin, "-hide_banner", "-loglevel", "error", "-nostdin", "-y",
		"-f", "lavfi", "-i", fmt.Sprintf("ddagrab=output_idx=%d:framerate=30", monIdx),
		"-frames:v", "1", "-vf", "hwdownload,format=bgra", out)
	if err != nil {
		m := winapi.MonitorAt(monIdx)
		err = ffmpeg.Run(ctx, ffmpegBin, "-hide_banner", "-loglevel", "error", "-nostdin", "-y",
			"-f", "gdigrab", "-offset_x", fmt.Sprint(m.Left), "-offset_y", fmt.Sprint(m.Top),
			"-video_size", fmt.Sprintf("%dx%d", m.Width, m.Height), "-i", "desktop", "-frames:v", "1", out)
	}
	return err
}
