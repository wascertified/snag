//go:build linux

package winapi

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

type RegValue struct {
	Name  string
	Str   string
	Num   uint32
	IsNum bool
}

func RegWrite(path string, values ...RegValue) error     { return nil }
func RegReadString(path, name string) (string, error) { return "", nil }
func RegDeleteTree(path string) error                 { return nil }
func RegDeleteValue(path, name string)                {}

type Drive struct {
	Root  string `json:"root"`
	Label string `json:"label"`
	Free  uint64 `json:"free"`
	Total uint64 `json:"total"`
}

func Drives() []Drive {
	free, total, _ := DiskFree("/")
	return []Drive{{Root: "/", Label: "Root", Free: free, Total: total}}
}

func CreateShortcut(lnk, target, workDir, args string) error { return nil }
func CloseProcess(image string)                              {}

func RunAfterExit(command string) error {
	cmd := exec.Command("/bin/sh", "-c", command)
	return cmd.Start()
}

type GPU struct {
	Name   string
	Vendor string
	Driver string
}

func GPUs() []GPU {
	matches, _ := filepath.Glob("/sys/class/drm/card*/device/vendor")
	var out []GPU
	for _, m := range matches {
		b, err := os.ReadFile(m)
		if err != nil {
			continue
		}
		v := strings.TrimSpace(strings.ToLower(string(b)))
		var vendor, name, driver string
		switch v {
		case "0x10de":
			vendor = "nvidia"
			name = "NVIDIA GPU"
			if drv, err := os.ReadFile("/sys/module/nvidia/version"); err == nil {
				driver = strings.TrimSpace(string(drv))
			}
		case "0x1002":
			vendor = "amd"
			name = "AMD GPU"
		case "0x8086":
			vendor = "intel"
			name = "Intel GPU"
		default:
			continue
		}
		if driver == "" {
			if link, err := os.Readlink(filepath.Join(filepath.Dir(m), "driver")); err == nil {
				driver = filepath.Base(link)
			}
		}
		out = append(out, GPU{Name: name, Vendor: vendor, Driver: driver})
	}
	return out
}

func WindowsBuild() int { return 0 }

func WindowsVersion() string {
	b, err := os.ReadFile("/etc/os-release")
	if err != nil {
		return "Linux"
	}
	for _, line := range strings.Split(string(b), "\n") {
		if v, ok := strings.CutPrefix(line, "PRETTY_NAME="); ok {
			return strings.Trim(v, `"`)
		}
	}
	return "Linux"
}
