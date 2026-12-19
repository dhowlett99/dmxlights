# dmxlights Version 4.0 Release Notes

## Introduction

**DMX Lights** (`dmxlights`) is an open-source macOS DMX512 lighting controller built for mobile DJs and live bands who want fast, reliable setup.

It pairs a **Novation Launchpad Mini Mk3** with **FTDI USB-to-RS485 DMX adapters** and uses readable YAML fixture definitions. Version 4.0 adds named fixture templates, **dual-universe DMX512 output (1,024 channels)**, native macOS serial and CoreAudio drivers with zero Homebrew dependencies, USB hot-plug recovery, and native Apple Silicon (`arm64`) support.

Built and tested on **macOS Tahoe 26.6.2 (build 25G83)** on **MacBook Air M5 (`arm64`)** using **Fyne v2.8.2**.

---

## New in Version 4.0

### Dual-Universe DMX512, Native Serial & CoreAudio Drivers

* **Dual-Universe DMX512 Output (1,024 Channels):** Control two independent 512-channel DMX universes (**Universe 1** and **Universe 2**) simultaneously across two USB DMX adapters.
* **Native macOS Serial Multi-OpenDMX Driver (`pkg/dmx`):** Replaced `libusb` (`oliread/usbdmx`) with a native macOS `termios`/`ioctl` driver using Apple's FTDI Virtual COM Port driver (`/dev/cu.usbserial-*`) at `250,000` baud (8N2) with hardware `BREAK`/`MAB` timing, removing `kextunload` steps.
* **Automatic Discovery & Hot-Plug Watcher:** Auto-binds FTDI interfaces to Universe 1 and Universe 2 on startup and reconnects adapters plugged in mid-show.
* **Non-Blocking Disconnect Recovery:** Uses `O_NONBLOCK` and `TIOCFLUSH` so unplugging a DMX adapter never stalls the UI or audio trigger engine.
* **Launchpad Hot-Plug & Throttle Protection:** Reconnects the Novation Launchpad Mini Mk3 automatically and prevents MIDI buffer overruns.
* **Native macOS CoreAudio Migration (`pkg/sound`):** Replaced PortAudio (`gordonklaus/portaudio`) with a self-contained Apple CoreAudio / AudioToolbox (`AudioQueue`) implementation, removing external Homebrew dependencies and adding Automatic Gain Control (AGC) peak-bucket fixes and unit/integration tests.

### Fixture Patching, UI & Playback Improvements

* **Per-Fixture Universe Addressing:** Fixtures support an optional `universe` field (`1` or `2`, defaulting to `1` for v3.x compatibility) alongside standard `1–512` channel addresses.
* **Save & Recall Fixture Templates:** Save and load reusable fixture channel configurations by name.
* **Fixture List Window & Scrollable Channel Editor:** Moved the Fixture List to a dedicated resizable window with a **Uni** (`1`/`2`) selector and pinned action buttons (`Load Fixture`, `Save Fixture`, `Cancel`, `OK`) in **Edit Channel Config**.
* **Dialog Focus & Keyboard Shortcuts:** Added `HighImportance` primary button highlighting, dropdown focus tracking, and **`Return`/`Enter`** (Save/OK) plus **`Escape`** (Cancel) shortcuts across editors and the Settings modal.
* **Settings Dialog & Universe Management:** Added live connection status for Universe 1 and Universe 2, zero-flicker in-memory universe swapping, and clean audio device switching.
* **Multi-Fixture & Sequence Stability:** Improved `MultiFixtureDevice` RGB cell detection (`Red1..Red8`) and dynamically sized per-fixture state buffers for groups with more than 8 fixtures.
* **Playback & Control Bug Fixes:**
  * Updated UI callbacks to Fyne `v2.8.2` (`fyne.Do`).
  * Fixed `stepClearFixture` defaulting `SequenceNumber` to `0`, preventing one sequence from clearing another sequence's static scene, GUI buttons, and Launchpad LEDs when starting or stopping.
  * Moved the 2-second static **Flash** button cycle off Fyne's main UI thread so the white flash renders immediately on click, and ensured **Reset** cleanly clears Static mode.
  * Fixed static brightness fades across levels of the same color.
  * Converted top-row **Tilt**, **Pan**, **Sensitivity**, and **Master** controls into buttons matching the bottom control row.


### Removal of Third-Party Launchpad Dependencies (pkg/pad & pkg/launchpad)

* Eliminated External MIDI Libraries: Removed https://github.com and https://github.com (along with legacy scgolang/launchpad and rakyll/launchpad patterns), leaving zero third-party MIDI dependencies in go.mod.
* Direct Apple CoreMIDI & IOKit Integration (pkg/pad/coremidi_darwin.c & pkg/pad/pad_darwin.go): Built a native cgo bridge using Apple's CoreMIDI, CoreFoundation, and IOKit frameworks on a dedicated CFRunLoopRun() thread for direct Launchpad Mini MK3 discovery, I/O, and USB hot-plug detection.
* Single-Frame SysEx Transmission & Batch Pacing (pkg/pad/pad.go & pkg/launchpad/launchpad.go): Replaced legacy 3-byte SysEx chunking (WriteSysExChunked) with serialized single-frame SysEx writes (WriteSysEx) capped at 16 LED specs per message (maxSpecsPerSysEx = 16), preventing USB-MIDI buffer overruns under heavy sequence load.
* Full MK3 Control Surface & Hot-Plug Support: Added support for Control Change (0xB0) top/side buttons alongside Note-On (0x90) grid pads, instant MIDINotification setup-change callbacks, and full unit test coverage in pkg/pad/pad_test.go.


---

## DMX Driver Architecture

![DMX Driver Changes](UsbDriverChanges.png)

---

## macOS Apple Silicon (`arm64`) Toolchain & Build Improvements

1. **Native `arm64` Go Toolchain:**
   * Replaced Intel Go (`/usr/local/go`) with native `darwin/arm64` Go via Homebrew (`/opt/homebrew/bin/go`).
2. **Zero-Dependency Linker, Codesign & `.dmg` Release (`Makefile`):**
   * Removed `PORTAUDIO_DYLIB` and external `/usr/local` / `/opt/homebrew` linker flags now that CoreAudio links directly against Apple system frameworks.
   * Set `-mmacosx-version-min=26.0` and `-Wl,-no_warn_duplicate_libraries` on `arm64`, updated `fyne` CLI tooling to `fyne.io/tools/cmd/fyne@latest`, added `-T /usr/bin/codesign` Keychain ACL support, and added `make release` to build a signed `.dmg` disk image.
3. **Xcode Command Line Tools:**
   * Updated `/Library/Developer/CommandLineTools` via `xcode-select --install` for current macOS Security framework headers.

---

## Upgrade Notes & Known Limitations

* **Backward Compatibility:** Existing v3.x YAML files without `universe:` default automatically to **Universe 1**.
* **Launchpad Compatibility:** Supports **Novation Launchpad Mini Mk3** only (Launchpad X uses different SysEx and velocity messages).

---

## Dependencies

* [Fyne v2.8.2](https://fyne.io "Fyne GUI Toolkit") — Cross-platform native GUI toolkit (`fyne.io/fyne/v2 v2.8.2`).
* [scgolang/midi](https://github.com "scgolang midi") — CoreMIDI integration for the Novation Launchpad Mini Mk3.
* **Apple CoreAudio / AudioToolbox** — Native macOS audio capture (`AudioQueue`) and device enumeration for sound triggers (zero external dependencies).
* Launchpad layout inspired by [scgolang/launchpad](https://github.com "scgolang launchpad") and [rakyll/launchpad](https://github.com "rakyll launchpad").

## Shared Libraries Used

```sh
otool -L ./dmxlights
```

Only Apple system frameworks and `libSystem.B.dylib` (`CoreAudio`, `AudioToolbox`, `CoreMIDI`, `IOKit`, `Cocoa`, `OpenGL`, `Security`, `Foundation`) are linked—zero third-party `.dylib` files are required.
