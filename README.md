# padLights

![padLighys](padlights_banner.png)

A DJ lighting controller built in Go for macOS.

**Pad Lights** (`padlights`) pairs a **Novation Launchpad Mini Mk3** control surface with affordable **FTDI USB-to-RS485 DMX interfaces** to drive multi-sequence RGB chases, multi-segment LED bars, moving-head scanners, and sound-reactive lighting scenes.

![Main Screen](mainScreen.png)

* **Control Surface:** Novation Launchpad Mini Mk3 (USB MIDI).
  > **Note:** `dmxlights` is not compatible with the Novation Launchpad X, which uses different SysEx commands and velocity messages.
* **DMX Interfaces (1 or 2 Universes):** One or two USB-to-RS485 TTL Serial Converter Adapters (FTDI FT232RL 75176 Module_AM) providing **1,024 channels** across **Universe 1** and **Universe 2**.
* **Platform:** Built and tested on macOS (Apple Silicon `arm64` and Intel `x86_64`).

## Documentation & Release Notes

* [Complete User & Developer Manual](Manual.md)
* [Version 4.0 Release Notes](Version4.0_Release_Notes.md)
* [Version 3.0 Release Notes](Version3.0_Release_Notes.md)
* [Version 2.0 Release Notes](Version2.0_Release_Notes.md)

---

## What's New in Version 4.0

* **Dual-Universe DMX512 Support (1,024 Channels):** Drive two concurrent 512-channel DMX universes (**Universe 1** and **Universe 2**) with per-fixture `universe` patching (`1` or `2`, defaulting to `1` for existing v3.x projects).
* **Native macOS Serial OpenDMX Driver:** Communicates directly through Apple's built-in FTDI Virtual COM Port driver (`/dev/cu.usbserial-*`) at `250,000` baud (8N2) with hardware BREAK/MAB framing—eliminating legacy `libusb` and `kextunload` workarounds.
* **USB Hot-Plug & Disconnect Recovery:** Automatically discovers and reconnects both FTDI DMX adapters and the Novation Launchpad Mini Mk3 mid-show without stalling playback.
* **Enhanced Fixture Editor & Keyboard Shortcuts:** Dedicated resizable Fixture List window with a **Uni** selector, save/load fixture configuration templates, `Escape` (Cancel) and `Return` (OK/Save) dialog shortcuts, and in-memory universe swapping in Settings.
* **Apple Silicon (`arm64`) & Fyne v2.8.2:** Native `darwin/arm64` build support alongside Intel `x86_64`.

---

## Architecture

![Architecture](Architecture.png)

### Core Dependencies

* Apple CoreMIDI & IOKit (native macOS Novation Launchpad Mini MK3 driver — zero external MIDI dependencies)
* Apple CoreAudio / AudioToolbox (native macOS audio capture — zero external PortAudio dependency)
* [fyne.io/fyne/v2](https://fyne.io)
* FTDI USB-to-Serial DMX interface support (native serial port hot-plug)

---

## Build & Installation (macOS)

### 1. Prerequisites

Install Xcode Command Line Tools, Go, and PortAudio via Homebrew:

```bash
xcode-select --install
brew install go portaudio pkg-config
```

### 2. Create a Self-Signed Code-Signing Certificate

1. Open **Keychain Access → Certificate Assistant → Create a Certificate**.
2. Name it `dmxlights`, choose **Self Signed Root Certificate**, and set Certificate Type to **Code Signing**.

### 3. Build, Test & Package

```bash
# Run unit tests across all packages
make test

# Build and sign the macOS application bundle
Build and sign `dmxlights.app`:

$ make deploy

Build a distributable `.dmg` disk image:

$ make release
```

Copy `dmxlights.app` into `/Applications` before launching so macOS persists Microphone permissions across updates.

---

## Fixtures UI Guide

![Fixtures UI Guide](FixtureEditorUIGuide.png)
