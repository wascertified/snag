//go:build linux

package gamedetect

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"time"

	"snag/internal/winapi"
)

type Info struct {
	Exe        string `json:"exe"`
	Name       string `json:"name"`
	IsGame     bool   `json:"isGame"`
	Fullscreen bool   `json:"fullscreen"`
}

var known = map[string]string{
	"cs2":                               "Counter-Strike 2",
	"cs2.exe":                           "Counter-Strike 2",
	"dota2":                             "Dota 2",
	"dota2.exe":                         "Dota 2",
	"hl2_linux":                         "Half-Life 2",
	"hl2.exe":                           "Half-Life 2",
	"left4dead2.exe":                    "Left 4 Dead 2",
	"terraria.bin.x86_64":               "Terraria",
	"terraria.exe":                      "Terraria",
	"stardewvalley":                     "Stardew Valley",
	"stardew valley.exe":                "Stardew Valley",
	"hollow_knight.x86_64":              "Hollow Knight",
	"hollow_knight.exe":                 "Hollow Knight",
	"factorio":                          "Factorio",
	"eldenring.exe":                     "Elden Ring",
	"cyberpunk2077.exe":                 "Cyberpunk 2077",
	"helldivers2.exe":                   "Helldivers 2",
	"r5apex.exe":                        "Apex Legends",
	"r5apex_dx12.exe":                   "Apex Legends",
	"overwatch.exe":                     "Overwatch 2",
	"rocketleague.exe":                  "Rocket League",
	"marvel-win64-shipping.exe":         "Marvel Rivals",
	"deadlock.exe":                      "Deadlock",
	"project8.exe":                      "Deadlock",
	"balatro.exe":                       "Balatro",
	"pathofexile_x64steam.exe":          "Path of Exile",
	"pathofexile.exe":                   "Path of Exile",
	"warframe.x64.exe":                  "Warframe",
	"vrchat.exe":                        "VRChat",
	"among us.exe":                      "Among Us",
	"lethal company.exe":                "Lethal Company",
	"repo.exe":                          "R.E.P.O.",
	"palworld-win64-shipping.exe":       "Palworld",
	"brawlhalla.exe":                    "Brawlhalla",
	"deadbydaylight-win64-shipping.exe": "Dead by Daylight",
	"geometrydash.exe":                  "Geometry Dash",
	"osu!":                              "osu!",
	"osu!.exe":                          "osu!",
	"gta5.exe":                          "GTA V",
	"gta5_enhanced.exe":                 "GTA V",
	"rustclient.exe":                    "Rust",
	"sober":                             "Roblox",
}

var ignored = map[string]bool{
	"chrome": true, "chromium": true, "firefox": true, "brave": true, "zen": true,
	"vlc": true, "mpv": true, "snag": true, "discord": true, "spotify": true,
	"code": true, "codium": true, "obs": true, "steam": true, "steamwebhelper": true,
	"wine64-preloader": true, "wineserver": true, "pressure-vessel": true,
}

var (
	mu   sync.Mutex
	last Info
	seen time.Time
)

var shipping = regexp.MustCompile(`(?i)[-_ ]?(win64[-_ ]shipping|win64|x64|x86_64|dx11|dx12|vulkan|client|shipping|launcher)$`)

func prettify(exe string) string {
	base := strings.TrimSuffix(filepath.Base(exe), filepath.Ext(exe))
	for {
		next := shipping.ReplaceAllString(base, "")
		if next == base || next == "" {
			break
		}
		base = next
	}
	base = strings.NewReplacer("_", " ", "-", " ").Replace(base)
	if base == "" {
		return "Desktop"
	}
	return strings.ToUpper(base[:1]) + base[1:]
}

func Current() Info {
	if fg, err := winapi.Foreground(); err == nil && fg.Exe != "" && fg.PID != os.Getpid() {
		exe := strings.ToLower(filepath.Base(fg.Exe))
		info := Info{Exe: exe, Fullscreen: fg.Fullscreen}
		if name, ok := known[exe]; ok && name != "" {
			info.Name, info.IsGame = name, true
		} else if !ignored[exe] {
			info.Name = prettify(fg.Exe)
			info.IsGame = fg.Fullscreen
		} else {
			info.Name = prettify(fg.Exe)
		}
		if info.IsGame {
			mu.Lock()
			last, seen = info, time.Now()
			mu.Unlock()
		}
		return info
	}

	// Wayland fallback: scan /proc for known native or Proton/Wine games.
	if info, ok := scanProc(); ok {
		mu.Lock()
		last, seen = info, time.Now()
		mu.Unlock()
		return info
	}
	return Info{Name: "Desktop"}
}

func scanProc() (Info, bool) {
	entries, err := os.ReadDir("/proc")
	if err != nil {
		return Info{}, false
	}
	for _, e := range entries {
		if !e.IsDir() {
			continue
		}
		if _, err := strconv.Atoi(e.Name()); err != nil {
			continue
		}
		commB, err := os.ReadFile(fmt.Sprintf("/proc/%s/comm", e.Name()))
		if err != nil {
			continue
		}
		comm := strings.ToLower(strings.TrimSpace(string(commB)))
		if name, ok := known[comm]; ok && name != "" {
			return Info{Exe: comm, Name: name, IsGame: true}, true
		}
		// Only inspect cmdline for Wine/Proton/launcher processes to avoid reading every PID.
		if !strings.Contains(comm, "wine") && !strings.Contains(comm, "proton") && !strings.Contains(comm, "preload") {
			continue
		}
		cmdB, err := os.ReadFile(fmt.Sprintf("/proc/%s/cmdline", e.Name()))
		if err != nil || len(cmdB) == 0 {
			continue
		}
		arg0 := string(bytes.SplitN(cmdB, []byte{0}, 2)[0])
		// Normalize Windows paths inside Wine/Proton commandlines.
		arg0 = strings.ReplaceAll(arg0, `\`, "/")
		base := strings.ToLower(filepath.Base(arg0))
		if name, ok := known[base]; ok && name != "" {
			return Info{Exe: base, Name: name, IsGame: true}, true
		}
	}
	return Info{}, false
}

func Recent(window time.Duration) Info {
	cur := Current()
	if cur.IsGame {
		return cur
	}
	mu.Lock()
	defer mu.Unlock()
	if !seen.IsZero() && time.Since(seen) < window {
		return last
	}
	return cur
}
