<p align="center">
  <img src="docs/banner.jpg" alt="Snag" width="100%">
</p>

<p align="center">
  <a href="../../releases/latest"><b>Download</b></a>
  &nbsp;&nbsp;/&nbsp;&nbsp;
  <a href="#build-it-yourself">Build</a>
  &nbsp;&nbsp;/&nbsp;&nbsp;
  <a href="../../issues/new?template=bug_report.yml">Report a bug</a>
  &nbsp;&nbsp;/&nbsp;&nbsp;
  <a href="https://discord.gg/N9wpJSZUnz">Discord</a>
</p>

<br>

Snag keeps the last minute of your game ready and saves it when you press **F8**. It runs on **Windows** and **Linux** and is made for PCs where Medal or ShadowPlay feel heavy: the GPU does the encoding, the buffer sits in RAM, and nothing touches your disk until you actually save something.

| | |
|---|---|
| **Under 1% CPU** | with NVENC, AMF, Quick Sync, or VAAPI doing the work |
| **0 MB written** | while you play, until you press save |
| **Local** | no account, no cloud, no telemetry |

<br>

<img src="docs/editor.jpg" alt="Clip editor" width="100%">

## What it does

**Capture.** Fullscreen games included, through Desktop Duplication on Windows or `xdg-desktop-portal` + PipeWire (`x11grab` fallback) on Linux. Game audio and mic each get their own track (with per-app Discord splitting on Windows 11). Snag can also wait until a game is open before it starts.

**Edit.** Trim, cut out the boring middle, merge clips, speed up, crop to 9:16 for Shorts, add motion blur, or squeeze a clip under Discord's free 20 MB limit. Plain trims don't re-encode, so they take about a second.

**Share.** Every save can land on your clipboard as a file, ready for Ctrl+V in Discord. Uploads go to catbox.moe or any ShareX custom uploader (`.sxcu`), and the link is copied for you.

**Stay small.** Old clips can be re-encoded to AV1, which usually halves them. Saving twice in a row extends one clip instead of making two that overlap. A mic track that stayed silent is dropped, and a storage limit clears the oldest clips first, never favourites.

<p align="center">
  <img src="docs/popup.png" alt="Save popup" width="92%">
</p>

On Windows, the popup is a plain window not injected into the game and hidden from capture. On Linux, save and bookmark notifications use standard desktop notifications (`org.freedesktop.Notifications`).

<img src="docs/library.jpg" alt="Library" width="100%">

## Hotkeys

| | |
|---|---|
| <kbd>F8</kbd> | save the last minute |
| <kbd>Shift</kbd> <kbd>F8</kbd> | save the last 15 seconds |
| <kbd>Ctrl</kbd> <kbd>F8</kbd> | screenshot |
| <kbd>Alt</kbd> <kbd>F8</kbd> | bookmark the moment |
| <kbd>Ctrl</kbd> <kbd>Alt</kbd> <kbd>F8</kbd> | start or stop capturing |

All of them can be changed. Press <kbd>?</kbd> in the app for the editor keys.

## What goes online

Only these, and each one can be turned off or just left unused:

- **FFmpeg**, from [BtbN/FFmpeg-Builds](https://github.com/BtbN/FFmpeg-Builds), when you click Download
- **Updates**, a check against this repo's releases a few times a day
- **Uploads**, when you upload a clip or turn on uploading new ones
- **AI titles and voice search**, sent straight to the provider whose key you added

## Installing

### Windows

Get `SnagSetup.exe` from the [latest release](../../releases/latest). It installs for your user only, no admin prompt. The first launch sets up FFmpeg, tests your GPU and shows the hotkeys.

> [!NOTE]
> The builds aren't code signed yet, so SmartScreen will say it protected your PC. Click **More info**, then **Run anyway**. Some antivirus apps are also wary of new unsigned programs that use global hotkeys and screen capture.

Updates install themselves. Snag compares the newest release tag here with its own version, downloads the new `Snag.exe`, checks it against the SHA-256 GitHub publishes for it, and swaps it in on the next launch.

### Linux

Download `snag-linux-amd64` from the [latest release](../../releases/latest) (or build from source below), make it executable, and move it into your PATH:

```bash
chmod +x snag-linux-amd64
mkdir -p ~/.local/bin
mv snag-linux-amd64 ~/.local/bin/snag
```

#### Runtime dependencies (Linux)

Snag uses system packages for WebKitGTK 6.0 UI, Wayland/X11 capture, PipeWire/PulseAudio sound, clipboard, and screenshots:

- **Fedora:**
  ```bash
  sudo dnf install gtk4 webkitgtk6.0 ffmpeg gstreamer1-plugins-base pipewire-gstreamer pulseaudio-utils wl-clipboard spectacle
  ```
  *(Optional for Intel hardware VAAPI encoding on Fedora: `intel-media-driver` from RPM Fusion nonfree.)*
- **Ubuntu / Debian (24.04+):**
  ```bash
  sudo apt install libgtk-4-0 libwebkitgtk-6.0-4 ffmpeg gstreamer1.0-pipewire gstreamer1.0-plugins-base pulseaudio-utils wl-clipboard grim
  ```
- **Arch Linux:**
  ```bash
  sudo pacman -S gtk4 webkitgtk-6.0 ffmpeg gst-plugin-pipewire gst-plugins-base libpulse wl-clipboard grim
  ```

> [!TIP]
> On Wayland, the first capture asks your desktop portal (`xdg-desktop-portal`) for screen-share permission once and saves a restore token so future starts are automatic. Enabling **Keep running when closed** in Settings lets you close the UI window to the system tray (dropping memory from ~270 MiB WebKitGTK down to ~50 MiB).

Optional desktop entry (`~/.local/share/applications/snag.desktop`):

```ini
[Desktop Entry]
Type=Application
Name=Snag
Comment=Lightweight replay buffer and clip editor
Exec=env MALLOC_ARENA_MAX=2 ~/.local/bin/snag
Icon=snag
Terminal=false
Categories=AudioVideo;Video;Recorder;
```

## Build it yourself

You need **Go** (1.26+) and **Node.js** (22+).

### Windows

```bat
build.bat          bin\Snag.exe and bin\SnagSetup.exe
build.bat debug    bin\Snag-debug.exe, with a console for logs
```

### Linux

Install the GTK4 and WebKitGTK 6.0 development headers first:

- **Fedora:** `sudo dnf install golang nodejs npm gcc pkg-config gtk4-devel webkitgtk6.0-devel`
- **Ubuntu / Debian (24.04+):** `sudo apt install golang-go nodejs npm build-essential pkg-config libgtk-4-dev libwebkitgtk-6.0-dev`
- **Arch Linux:** `sudo pacman -S go nodejs npm base-devel pkgconf gtk4 webkitgtk-6.0`

Then build:

```bash
./build.sh         # bin/snag
./build.sh debug   # bin/snag-debug
```

Local builds don't update themselves. `npm run dev` inside `frontend` opens the UI in a browser with fake data (`?mock`).

<details>
<summary><b>Releasing</b></summary>

<br>

Push a tag and GitHub Actions builds both Windows (`Snag.exe`, `SnagSetup.exe`) and Linux (`snag-linux-amd64`), writes `checksums.txt`, and publishes the release:

```bash
git tag v0.2.0
git push origin v0.2.0
```

The release notes are what people see in What's new after updating.

</details>

<details>
<summary><b>How capture works</b></summary>

<br>

1. **Windows:** FFmpeg grabs the screen with `ddagrab` (or WGC/GDI fallback) and encodes with NVENC, AMF, or Quick Sync.
   **Linux:** On Wayland, Snag opens an `xdg-desktop-portal` ScreenCast stream and pipes raw `I420` frames from `gst-launch-1.0 pipewiresrc` into FFmpeg (`x11grab` fallback on X11), encoding with NVENC, VAAPI, Quick Sync, or CPU.
2. **Audio:** Captured in Go via WASAPI on Windows or `parec` (PipeWire/PulseAudio) on Linux and piped into FFmpeg, one track each.
3. **Buffer & Save:** FFmpeg writes MPEG-TS with a keyframe every second. Snag splits it at keyframes, keeps the last N seconds in a ring buffer, and remuxes into MP4 without re-encoding on save.

Closing the window destroys the webview, so the tray process idles on minimal RAM.

</details>

<details>
<summary><b>Project layout</b></summary>

<br>

```
main.go, core.go, service.go   app setup, tray, hotkeys, everything the UI calls
screenshot_*.go                Windows (ddagrab/gdigrab) and Linux (spectacle/grim/x11grab) screenshots
updater.go, diagnostics.go     self update from GitHub releases, bug report text
internal/recorder              capture pipeline, portal/x11grab/ddagrab, saving
internal/tsbuf                 MPEG-TS parser and keyframe ring buffer
internal/wasapi                WASAPI (Windows) and parec/pactl (Linux) audio capture
internal/winapi                OS layer: pipes/FIFOs, clipboard, popups/D-Bus, trash, key protection
internal/gamedetect            active game detection (foreground window & /proc)
internal/ffmpeg                find, download and test FFmpeg
internal/jobs                  exports, cuts, merges, shrinking
internal/library               clip index, thumbnails, waveforms, storage limit
internal/mediaserver           local server so the player can seek
internal/upload                catbox and ShareX custom uploaders
internal/ai                    titles and transcripts
installer/                     Windows SnagSetup.exe
frontend/                      React, Tailwind, Radix, Phosphor icons
```

</details>

<details>
<summary><b>Known limits</b></summary>

<br>

- Supports Windows 10/11 and Linux (Wayland & X11). macOS is not supported yet.
- Snag records a whole display.
- Discord on its own track needs Windows 11.
- The editor plays the first audio track. Track mutes apply to exports.
- Motion blur blends frames, so it's much stronger on 120 or 144 fps recordings.
- Trims without re-encoding snap to the nearest keyframe, about a second.

</details>

## Bugs

Settings, About, **Copy diagnostics** gives you versions, GPU and driver, encoder results and the last log lines, never your keys. Paste that into a [bug report](../../issues/new?template=bug_report.yml). The full log is in `%LOCALAPPDATA%\Snag\snag.log` on Windows or `~/.local/share/Snag/snag.log` on Linux.

<br>

<sub>MIT licensed. FFmpeg is downloaded separately under its own license. The popup font is Instrument Sans (SIL OFL). The game footage in the screenshots is from SuperTuxKart, Red Eclipse, osu!, Luanti and OpenArena, all free and open source.</sub>

<sub>This repository includes code and docs written with AI help, alongside code written by hand. All of it gets reviewed before it ships.</sub>
