//go:build linux

package winapi

import (
	"bytes"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
)

func HideConsole(cmd *exec.Cmd, lowPriority bool) {}

func DiskFree(path string) (free, total uint64, err error) {
	var st syscall.Statfs_t
	if err := syscall.Statfs(path, &st); err != nil {
		return 0, 0, err
	}
	bsize := uint64(st.Bsize)
	return st.Bavail * bsize, st.Blocks * bsize, nil
}

// ProcessUsage returns CPU time in 100ns ticks (matching Windows FILETIME units)
// and resident set size in bytes.
func ProcessUsage(pid int) (cpu uint64, mem uint64, err error) {
	b, err := os.ReadFile(fmt.Sprintf("/proc/%d/stat", pid))
	if err != nil {
		return 0, 0, err
	}
	s := string(b)
	rparen := strings.LastIndexByte(s, ')')
	if rparen < 0 || rparen+2 >= len(s) {
		return 0, 0, errors.New("malformed /proc/stat")
	}
	fields := strings.Fields(s[rparen+2:])
	// fields[11] = utime, fields[12] = stime (in USER_HZ, 100 Hz on Linux)
	if len(fields) < 13 {
		return 0, 0, errors.New("short /proc/stat")
	}
	utime, _ := strconv.ParseUint(fields[11], 10, 64)
	stime, _ := strconv.ParseUint(fields[12], 10, 64)
	cpu = (utime + stime) * 100_000

	mem = readPSS(pid)
	if mem == 0 {
		if mb, err := os.ReadFile(fmt.Sprintf("/proc/%d/statm", pid)); err == nil {
			mf := strings.Fields(string(mb))
			if len(mf) >= 2 {
				rss, _ := strconv.ParseUint(mf[1], 10, 64)
				mem = rss * uint64(os.Getpagesize())
			}
		}
	}
	return cpu, mem, nil
}

func readPSS(pid int) uint64 {
	b, err := os.ReadFile(fmt.Sprintf("/proc/%d/smaps_rollup", pid))
	if err != nil {
		return 0
	}
	for _, line := range strings.Split(string(b), "\n") {
		if rest, ok := strings.CutPrefix(line, "Pss:"); ok {
			kb, _ := strconv.ParseUint(strings.TrimSuffix(strings.TrimSpace(rest), " kB"), 10, 64)
			return kb * 1024
		}
	}
	return 0
}

// TreeUsage returns CPU ticks (100ns units) per PID and total PSS memory in bytes
// across rootPID and all of its descendant processes (WebKit, FFmpeg, GStreamer, parec).
func TreeUsage(rootPID int) (map[int]uint64, uint64) {
	procs := Processes()
	children := make(map[int][]int)
	for _, p := range procs {
		children[p.PPID] = append(children[p.PPID], p.PID)
	}
	seen := map[int]bool{rootPID: true}
	queue := []int{rootPID}
	for len(queue) > 0 {
		cur := queue[0]
		queue = queue[1:]
		for _, ch := range children[cur] {
			if !seen[ch] {
				seen[ch] = true
				queue = append(queue, ch)
			}
		}
	}
	cpuMap := make(map[int]uint64, len(seen))
	var totalMem uint64
	for pid := range seen {
		if c, m, err := ProcessUsage(pid); err == nil {
			cpuMap[pid] = c
			totalMem += m
		}
	}
	return cpuMap, totalMem
}

type Rect struct{ Left, Top, Right, Bottom int32 }

type ForegroundInfo struct {
	PID        int
	Exe        string
	Title      string
	Class      string
	Fullscreen bool
}

func Foreground() (ForegroundInfo, error) {
	// Works on X11 and for XWayland windows when xdotool is installed.
	if os.Getenv("DISPLAY") != "" {
		if xdo, err := exec.LookPath("xdotool"); err == nil {
			out, err := exec.Command(xdo, "getactivewindow", "getwindowpid").Output()
			if err == nil {
				pid, _ := strconv.Atoi(strings.TrimSpace(string(out)))
				if pid > 0 {
					exe, _ := os.Readlink(fmt.Sprintf("/proc/%d/exe", pid))
					titleOut, _ := exec.Command(xdo, "getactivewindow", "getwindowname").Output()
					return ForegroundInfo{
						PID:   pid,
						Exe:   exe,
						Title: strings.TrimSpace(string(titleOut)),
					}, nil
				}
			}
		}
	}
	return ForegroundInfo{}, errors.New("foreground window unavailable")
}

type Monitor struct {
	Index   int     `json:"index"`
	Name    string  `json:"name"`
	Left    int     `json:"left"`
	Top     int     `json:"top"`
	Width   int     `json:"width"`
	Height  int     `json:"height"`
	Primary bool    `json:"primary"`
	Scale   float64 `json:"scale"`
	Handle  uintptr `json:"-"`
}

func Monitors() []Monitor {
	if mons := monitorsXrandr(); len(mons) > 0 {
		return mons
	}
	return []Monitor{{Index: 0, Name: "Display 1", Width: 1920, Height: 1080, Primary: true, Scale: 1}}
}

func monitorsXrandr() []Monitor {
	xrandr, err := exec.LookPath("xrandr")
	if err != nil {
		return nil
	}
	out, err := exec.Command(xrandr, "--current").Output()
	if err != nil {
		return nil
	}
	var list []Monitor
	for _, line := range strings.Split(string(out), "\n") {
		if !strings.Contains(line, " connected") {
			continue
		}
		fields := strings.Fields(line)
		if len(fields) < 3 {
			continue
		}
		name := fields[0]
		primary := false
		geom := ""
		for _, f := range fields[2:] {
			if f == "primary" {
				primary = true
				continue
			}
			if strings.Contains(f, "x") && strings.Contains(f, "+") {
				geom = f
				break
			}
		}
		if geom == "" {
			continue
		}
		// format: WxH+X+Y
		wh, xy, ok := strings.Cut(geom, "+")
		if !ok {
			continue
		}
		wStr, hStr, ok := strings.Cut(wh, "x")
		if !ok {
			continue
		}
		xStr, yStr, _ := strings.Cut(xy, "+")
		w, _ := strconv.Atoi(wStr)
		h, _ := strconv.Atoi(hStr)
		x, _ := strconv.Atoi(xStr)
		y, _ := strconv.Atoi(yStr)
		if w <= 0 || h <= 0 {
			continue
		}
		list = append(list, Monitor{
			Index:   len(list),
			Name:    name,
			Left:    x,
			Top:     y,
			Width:   w,
			Height:  h,
			Primary: primary,
			Scale:   1,
		})
	}
	return list
}

func MonitorAt(i int) Monitor {
	ms := Monitors()
	if i >= 0 && i < len(ms) {
		return ms[i]
	}
	for _, m := range ms {
		if m.Primary {
			return m
		}
	}
	if len(ms) > 0 {
		return ms[0]
	}
	return Monitor{Width: 1920, Height: 1080, Primary: true, Scale: 1}
}

func Recycle(paths ...string) error {
	var clean []string
	for _, p := range paths {
		if p != "" {
			clean = append(clean, filepath.Clean(p))
		}
	}
	if len(clean) == 0 {
		return nil
	}
	if gio, err := exec.LookPath("gio"); err == nil {
		args := append([]string{"trash"}, clean...)
		if err := exec.Command(gio, args...).Run(); err == nil {
			return nil
		}
	}
	for _, p := range clean {
		if err := os.Remove(p); err != nil && !os.IsNotExist(err) {
			return err
		}
	}
	return nil
}

func PlayWav(wav []byte) {
	if len(wav) == 0 {
		return
	}
	go func() {
		for _, bin := range []string{"paplay", "pw-play"} {
			p, err := exec.LookPath(bin)
			if err != nil {
				continue
			}
			cmd := exec.Command(p, "-")
			cmd.Stdin = bytes.NewReader(wav)
			if cmd.Run() == nil {
				return
			}
		}
	}()
}
