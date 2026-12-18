# dmxlights Version 4.0 Release Notes

## Introduction

**DMX Lights** (`dmxlights`) is an open-source macOS application for controlling DMX512 lighting fixtures, designed for small-to-medium mobile DJ rigs and live bands with fast, straightforward setup.

It pairs a **Novation Launchpad Mini Mk3** control surface with affordable **FTDI USB-to-RS485 DMX adapters**. Instead of maintaining a rigid, monolithic fixture library, fixtures are defined in simple, human-readable YAML files—and Version 4.0 introduces the ability to save and recall individual fixture configurations directly by name, alongside **dual-universe DMX512 output (1,024 channels)**, a native macOS serial OpenDMX driver, USB hot-plug recovery, and native Apple Silicon (`arm64`) support.

Built and tested on **macOS Tahoe 26.6.2 (build 25G83)** on **MacBook Air M5 (`arm64`)** using **Fyne v2.8.2**.

---

## New in Version 4.0

### Dual-Universe DMX512 & Native Serial Driver

* **Dual-Universe DMX512 Output (1,024 Channels):** Run two independent 512-channel DMX universes (**Universe 1** and **Universe 2**) concurrently across two USB-to-DMX interfaces.
* **Native macOS Serial Multi-OpenDMX Driver (`pkg/dmx`):** Replaced the legacy `libusb` driver (`oliread/usbdmx`) with a native macOS `termios`/`ioctl` serial implementation communicating directly through Apple's built-in FTDI Virtual COM Port driver (`/dev/cu.usbserial-*`) at `250,000` baud, 8N2, with hardware `BREAK` and `MAB` timing—eliminating `kextunload` workarounds.
* **Automatic Discovery & Hot-Plug Watcher:** Connected FTDI OpenDMX interfaces are automatically discovered at startup and bound to Universe 1 and Universe 2, while a background watcher detects and reconnects interfaces plugged in mid-show.
* **Non-Blocking Disconnect Recovery:** Serial port writes and flushes run in non-blocking mode (`O_NONBLOCK` / `TIOCFLUSH`) so unplugging a DMX cable never stalls the UI or audio engine.
* **Launchpad Hot-Plug & Throttle Protection:** Added automatic USB reconnection for the Novation Launchpad Mini Mk3 and a throttle fix to prevent overrunning the Launchpad MIDI buffer.
* **Replaced PortAudio** with native macOS CoreAudio for audio beat detection, removing external Homebrew dependencies.

### Fixture Patching, UI & Playback Improvements

* **Per-Fixture Universe Addressing:** Fixtures now support an explicit `universe` property (`1` or `2`, defaulting to `1` for full backward compatibility with v3.x project YAML files) alongside standard `1–512` DMX channel addressing.
* **Save & Recall Fixture Templates:** Save and load individual fixture channel configurations by name from the fixture library.
* **Dedicated Fixture List Window & Scrollable Channel Editor:** Moved the Fixture List into its own resizable window with a **Uni** (`1`/`2`) selector, and pinned action buttons (`Load Fixture`, `Save Fixture`, `Cancel`, `OK`) in **Edit Channel Config** so buttons never clip on multi-channel fixtures.
* **Dialog Keyboard Shortcuts:** Wired **`Escape`** to **Cancel** and **`Return` / `Enter`** to **OK / Save** across dialogs and the Fixture List window.
* **Settings Universe Management:** Added live connection status monitoring for Universe 1 and Universe 2 and zero-flicker in-memory universe swapping without resetting active serial connections (ideal for clone FTDI adapters sharing identical serial numbers).
* **Multi-Fixture & Sequence Stability:** Improved `MultiFixtureDevice` RGB cell detection (`Red1..Red8`) and dynamically sized per-fixture sequence state buffers when groups exceed 8 fixtures.
* **Playback & Control Bug Fixes:**
  * Updated to the Fyne `v2.8.2` threading model (`fyne.Do`).
  * Fixed momentary **Flash** buttons in Static mode to flash between white and the active static color, and ensured **Reset** cleanly disables Static mode and clears off-colors to black.
  * Fixed static fades across different brightness levels of the same color.
  * Converted top-row **Tilt**, **Pan**, **Sensitivity**, and **Master** controls into buttons matching the bottom control row.\

---

## DMX Driver Architecture

![DMX Driver Changes](UsbDriverChanges.png)

---

## macOS Apple Silicon (`arm64`) Toolchain & Build Improvements

The macOS build environment was migrated from legacy Intel (`x86_64`) to native Apple Silicon (`arm64`):

1. **Go Toolchain Migration (`amd64` → `arm64`):**
   * Removed legacy Intel Go (`/usr/local/go`) and hardcoded `GOROOT` / `/usr/local/go/bin` overrides, installing native `darwin/arm64` Go via Homebrew (`/opt/homebrew/bin/go`).
2. **Homebrew, Linker & Codesign Updates (`Makefile`):**
   * Updated `PKG_CONFIG_PATH`, `CGO_LDFLAGS`, and `codesign --remove-signature` paths from `/usr/local` to `/opt/homebrew` for `arm64` `libportaudio.2.dylib`.
   * Set `-mmacosx-version-min=26.0` and `-Wl,-no_warn_duplicate_libraries` on `arm64` for clean, zero-warning builds and test runs.
   * Resolved `GOPATH` dynamically via `$(shell go env GOPATH)` for `make deploy` and updated keychain signing to `$(HOME)/Library/Keychains/login.keychain-db`.
   * Configured `CGO_LDFLAGS` in VS Code `go.testEnvVars` so editor test runs inherit the same linker flags.
3. **Xcode Command Line Tools:**
   * Updated `/Library/Developer/CommandLineTools` via `xcode-select --install` for modern macOS Security framework SDK headers.

---

## Upgrade Notes & Known Limitations

* **Backward Compatibility:** Existing v3.x `fixtures.yaml` files without a `universe:` field automatically default to **Universe 1** on load.
* **Launchpad Compatibility:** Supports **Novation Launchpad Mini Mk3** only (Launchpad X uses different SysEx and velocity messages).

---

## Dependencies

* [Fyne v2.8.2](https://fyne.io) — Cross-platform native GUI toolkit for Go (`fyne.io/fyne/v2 v2.8.2`).
* [scgolang/midi](https://github.com) — CoreMIDI integration for the Novation Launchpad Mini Mk3.
* [PortAudio](http://portaudio.com) & [gordonklaus/portaudio](https://github.com) — Cross-platform audio I/O for sound-reactive triggers.
* Launchpad interface inspired by [scgolang/launchpad](https://github.com) and [rakyll/launchpad](https://github.com).

## Shared Libraries Used

otool -L ./dmxlights

``` sh
    /System/Library/Frameworks/Foundation.framework/Versions/C/Foundation (compatibility version 300.0.0, current version 5026.5.4)
        /System/Library/Frameworks/UserNotifications.framework/Versions/A/UserNotifications (compatibility version 1.0.0, current version 1.0.0)
        /usr/lib/libobjc.A.dylib (compatibility version 1.0.0, current version 228.0.0)
        /usr/lib/libresolv.9.dylib (compatibility version 1.0.0, current version 1.0.0)
        /System/Library/Frameworks/AppKit.framework/Versions/C/AppKit (compatibility version 45.0.0, current version 2685.60.104)
        /System/Library/Frameworks/CoreFoundation.framework/Versions/A/CoreFoundation (compatibility version 150.0.0, current version 5026.5.4)
        /System/Library/Frameworks/CoreMIDI.framework/Versions/A/CoreMIDI (compatibility version 1.0.0, current version 69.0.0)
        /System/Library/Frameworks/IOKit.framework/Versions/A/IOKit (compatibility version 1.0.0, current version 275.0.0)
        /opt/homebrew/opt/portaudio/lib/libportaudio.2.dylib (compatibility version 3.0.0, current version 3.0.0)
        /System/Library/Frameworks/CoreAudio.framework/Versions/A/CoreAudio (compatibility version 1.0.0, current version 1.0.0)
        /System/Library/Frameworks/AudioToolbox.framework/Versions/A/AudioToolbox (compatibility version 1.0.0, current version 1000.0.0)
        /System/Library/Frameworks/AudioUnit.framework/Versions/A/AudioUnit (compatibility version 1.0.0, current version 1.0.0)
        /System/Library/Frameworks/CoreServices.framework/Versions/A/CoreServices (compatibility version 1.0.0, current version 1226.0.0)
        /System/Library/Frameworks/Cocoa.framework/Versions/A/Cocoa (compatibility version 1.0.0, current version 24.0.0)
        /System/Library/Frameworks/CoreVideo.framework/Versions/A/CoreVideo (compatibility version 1.2.0, current version 734.4.0)
        /System/Library/Frameworks/OpenGL.framework/Versions/A/OpenGL (compatibility version 1.0.0, current version 1.0.0)
        /System/Library/Frameworks/Security.framework/Versions/A/Security (compatibility version 1.0.0, current version 61901.120.67)
        /usr/lib/libSystem.B.dylib (compatibility version 1.0.0, current version 1356.0.0)
        /System/Library/Frameworks/CoreGraphics.framework/Versions/A/CoreGraphics (compatibility version 64.0.0, current version 1965.5.1)
```
