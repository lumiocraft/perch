<p align="center">
  <img src="assets/demo.gif" alt="Perch: a robin sits on a window title bar, flies to the next window when you switch, and chirps when clicked" width="360">
</p>

<h1 align="center">Perch</h1>

<p align="center">
  <a href="https://github.com/lumiocraft/perch/actions/workflows/ci.yml"><img src="https://github.com/lumiocraft/perch/actions/workflows/ci.yml/badge.svg" alt="CI"></a>
  <a href="https://github.com/lumiocraft/perch/releases/latest"><img src="https://img.shields.io/github/v/release/lumiocraft/perch?color=555555" alt="Release"></a>
  <a href="LICENSE"><img src="https://img.shields.io/github/license/lumiocraft/perch?color=555555" alt="License: MIT"></a>
  <img src="https://img.shields.io/badge/platform-Windows%2010%20%7C%2011-555555" alt="Platform">
</p>

<p align="center">
  A little bird that lives on the title bar of the window you are using.<br>
  Switch windows and it flies across to the new one. Click it and it chirps.<br>
  One small exe. No Java, no installer, no account, no network.
</p>

<p align="center">
  <a href="../../releases/latest"><b>Download for Windows</b></a>
  &nbsp;|&nbsp;
  <a href="#the-birds">The birds</a>
  &nbsp;|&nbsp;
  <a href="#build-it-yourself">Build it yourself</a>
</p>

---


## Step by step

1. **Run it.** The bird sits on the title bar of the window in front.
   ![Step 1: bird on a title bar](assets/step1.png)
2. **Switch windows.** It flies to the title bar of the new window.
   ![Step 2: flying to the next window](assets/step2.png)
3. **Click the bird.** It hops, chirps and throws music notes.
   ![Step 3: chirping after a click](assets/step3.png)

These three are frames of `assets/demo.gif`, drawn by the app's own renderer with a fake title bar and a scripted cursor. They are not captures of a real Windows desktop.

## About the images

`assets/demo.gif` and `assets/birds.png` are drawn by the app's own renderer (`go run ./cmd/perch --gif`) with a fake title bar and a scripted cursor. They are not screenshots of the Windows window. The earlier real-window screenshot showed the old look, so it was removed; a new one needs a Windows run, which has not been done yet. The `evidence` workflow below captures them on a real Windows runner.

## Design

Warm cream stage in the images, solid shapes, hard edges. Bird colors are warm or green only, no blue or purple. No gradients, glow, blur or translucent shadows.

## What it does

- **Perches on your active window.** It stands on the title bar of whatever window is in front, near the right end, and rides along when you drag that window around.
- **Follows you between windows.** Switch to another window and it takes off, arcs across the screen and lands on the new title bar. No teleporting.
- **Chirps when clicked.** Click the bird and it hops, sings and floats a couple of music notes up. Click it again. It never gets tired of it.
- **Small idle habits.** It blinks, preens, bobs a little while standing, and naps with its eyes closed if you leave it alone for a while.
- **Stays out of the way.** It floats above your windows, never takes focus, and clicks pass straight through the empty space around it.

<p align="center"><img src="assets/birds.png" alt="Robin, Sparrow, Sunny, Olive, Rose, Snow, Raven and Ember: eight original birds drawn in code" width="760"></p>

## The birds

| Bird | What it is |
|---|---|
| **Robin** | a round little robin with a red chest (default) |
| **Sparrow** | a plain brown sparrow with a cream belly |
| **Sunny** | a yellow finch with a tiny crest |
| **Olive** | an olive-green parakeet |
| **Rose** | a rosy finch with a pale belly |
| **Snow** | a fluffy cream dove with a crest |
| **Raven** | a black raven, no nonsense |
| **Ember** | a charcoal firebird with an orange belly |

Right-click the tray icon to switch bird, change the size (Tiny / Small / Medium / Large), move it along the title bar, pause it, or start it with Windows.

## Install

1. Open the [latest release](../../releases/latest) and download `perch-VERSION-windows-amd64.zip` (VERSION is the release number) (`arm64` for Windows on ARM).
2. Unzip it anywhere and double-click `perch.exe`.
3. The bird appears on the title bar of the window in front, and a little icon appears in the tray.

No installer, no admin rights, no background service, no account. Delete the folder to remove it (use **Quit** in the tray menu first, and turn off **Start with Windows** if you enabled it).

> Windows SmartScreen may say "Windows protected your PC" because the file is new and not code-signed (signing costs money this project does not have). Choose **More info**, then **Run anyway**. You can also [build it yourself](#build-it-yourself) and read every line first.

Every release has a `SHA256SUMS.txt`. To check your download, run `Get-FileHash perch-VERSION-windows-amd64.zip` in PowerShell and compare it with the matching line.

## Use

| Action | What happens |
|---|---|
| Switch windows | the bird flies to the new window's title bar |
| Move a window | the bird stays on the title bar and rides with it |
| Click the bird | chirp: it hops, sings and throws music notes |
| Right-click the tray icon | Bird, Size, Move along the title bar, Pause, Start with Windows, Quit |
| Leave it alone | it blinks, preens, bobs, and eventually naps |

## Upgrading from 1.2.1 or older

The app, the ZIP, the settings folder and the Start with Windows entry lost the "Lumio" prefix. On first run it copies your old settings from `%AppData%\Lumio\Perch` to `%AppData%\Perch` (the old file is left in place, delete it if you like) and moves an old "Start with Windows" entry to the new name. Delete the old `lumio-perch.exe` folder.

## Privacy

- **No network code at all.** The exe makes no connections and sends nothing anywhere.
- **No keyboard hook, no screen capture.** It asks Windows for the rectangle of the foreground window and the cursor position, and that is all it reads. It does not read window titles, window contents, or anything you type.
- **One config file**, `%AppData%\Perch\config.json`, holding the bird you picked, its size and where along the title bar it sits.

## Why another desktop pet?

The famous ones are Shimeji and its forks: a Java applet from 2009 that wants a JRE, drags whole sprite folders around, and gets slow when you pile up several characters. The newer ones (Shijima-Qt, VPet, the Steam ones) look nicer but are big frameworks, and people still report them eating frames while a game is running. Perch is the small version of the idea: one native exe, under 3 MB, no runtime, and it only reacts to the one thing it needs, which window is in front. It never covers your work because it stands on the title bar, not on the page.

If you want a pet that follows your cursor instead, try [Lumio PawPal](https://github.com/lumiocraft/pawpal). For something squishier, there is [Lumio Squish](https://github.com/lumiocraft/squish).

## Build it yourself

You need [Go](https://go.dev/dl/) 1.22 or newer.

```sh
git clone https://github.com/lumiocraft/perch.git
cd perch
go test ./...
GOOS=windows GOARCH=amd64 go build -ldflags "-s -w -H=windowsgui" -o perch.exe ./cmd/perch
```

On Windows, `.\build.ps1` builds both architectures and a zip. `go run ./cmd/perch --gif` regenerates the README images on any OS (no window needed).

## How it works

- The bird is drawn by a small software renderer (`internal/bird`): ellipses, polygons and curves, anti-aliased by supersampling. Original art drawn in code, no image assets.
- The perch is the foreground window's rectangle from Win32 (`GetForegroundWindow` + `GetWindowRect`). When that rectangle changes, the model flies to it: an eased path with a sine arc, so it hops between windows instead of snapping.
- The model (`internal/bird/model.go`) has no Windows code: perching, flying, blinking, preening, chirping and the note particles all live there, which is what the unit tests cover. The Win32 layer is `internal/overlay`.
- The window is a transparent layered Win32 window: per-pixel alpha, always on top, never focused, and fully transparent pixels let clicks through.
- Plain Go with direct Win32 calls via `golang.org/x/sys/windows`: no cgo, no GUI toolkit, no web view.

## Known limits

- Windows 10 and 11 only.
- The bird stands near the right end of the title bar. Apps with custom, very thin or hidden title bars (some games, some Electron apps in full screen) give it nowhere to stand, so it falls back to the top right corner of your screen.
- Not code-signed, so SmartScreen warns the first time. That is expected for a free unsigned exe.
- Nobody has watched it on a real desktop yet: it is tested by unit tests and by a real Windows runner in CI (`--selftest` builds the window and runs 200 frames), not by human eyes on a physical PC. If something feels off, please open an issue with your Windows version.
- It is always on top. Use **Pause** or quit it for full-screen games.

## License

MIT, see [LICENSE](LICENSE). The birds are original art drawn in code by this project.
