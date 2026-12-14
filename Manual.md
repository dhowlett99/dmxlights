# DMX Lights (`dmxlights`) — User & Developer Manual (v4.0)

**DMX Lights** (`dmxlights`) is an open-source macOS DMX512 lighting controller built for mobile DJs, live bands, and small-to-medium stage rigs. It pairs a **Novation Launchpad Mini Mk3** tactile grid with up to **two concurrent FTDI USB-to-RS485 DMX adapters** (1,024 channels across **Universe 1** and **Universe 2**), providing multi-sequence RGB chases, moving-head scanner patterns, sound-reactive triggers, and scene presets.

---

## Table of Contents

### Part I: End-User & Lighting Operator Guide

1. [Hardware Requirements](#1-hardware-requirements)
2. [Installation & First Launch](#2-installation--first-launch)
3. [Launchpad Mini Mk3 Grid & Button Reference](#3-launchpad-mini-mk3-grid--button-reference)
4. [Context-Sensitive & Editing Modes (`// S E L E C T` Use Cases)](#4-context-sensitive--editing-modes--s-e-l-e-c-t-use-cases)
5. [Configuring Fixtures, Dual Universes & YAML Files](#5-configuring-fixtures-dual-universes--yaml-files)
6. [Operator Troubleshooting](#6-operator-troubleshooting)

### Part II: Developer & Build Guide

7. [Architecture & Core Dependencies](#7-architecture--core-dependencies)
8. [macOS Toolchain Setup (`arm64` & `x86_64`)](#8-macos-toolchain-setup-arm64--x86_64)
9. [Serial DMX Driver & Legacy Catalina Notes](#9-serial-dmx-driver--legacy-catalina-notes)
10. [Building, Testing & Packaging (`Makefile`)](#10-building-testing--packaging-makefile)

---

# Part I: End-User & Lighting Operator Guide

## 1. Hardware Requirements
* **Computer:** Apple Mac (Apple Silicon `arm64` or Intel `x86_64`).
* **Control Surface:** **Novation Launchpad Mini Mk3** via USB (supports USB hot-plugging).
  > **Compatibility Note:** The Novation Launchpad X is **not** supported because it uses different SysEx commands and sends velocity messages that `dmxlights` does not process.
* **DMX Interfaces (1 or 2 Universes):** One or two USB-to-RS485 TTL Serial Converter Adapters (**FTDI FT232RL 75176 Module_AM** or compatible `/dev/cu.usbserial-*` FTDI adapters), providing **512 channels per universe** (up to **1,024 channels total**).
* **Audio Input (Optional):** Built-in Mac microphone or USB audio interface for 800Hz sound-activated triggers.
* **Lighting Fixtures:** Standard 3-pin or 5-pin DMX512 fixtures (RGB PAR cans, multi-segment LED bars/uplighters, moving heads/scanners, relays/projectors).

---

## FTDI DMX Interface Wiring

FTDI Connector Wiring
![DMX Interface](./DMXInterfaceFTDIInterfaceWiring.png)

XLR Connector Wiring (rear view)
![XLR Connector Wiring](/DmxInterfaceWiringXLRSocket.png)

---

## 2. Installation & First Launch
1. **Install the App:** Copy `dmxlights.app` into your Mac's **`/Applications`** folder (and optionally drag it to your Dock).
2. **Connect Hardware:** Plug in your **Novation Launchpad Mini Mk3** and one or two **FTDI DMX interfaces** via USB.
   * `dmxlights` automatically discovers connected `/dev/cu.usbserial-*` interfaces at startup and continues watching for USB hot-plug events while running.
   * **Single-Universe Operation:** If only one FTDI adapter is connected, it binds to **Universe 1** and **Universe 2** safely no-ops without errors.
   * **Offline Mode:** If no FTDI adapters or Launchpad are connected, `dmxlights` starts cleanly so you can edit projects and fixtures.
3. **Grant Microphone Access:** On first launch, macOS will prompt: **`“dmxlights.app” would like to access the microphone`**. Click **OK** to enable sound-to-light triggering.

---

## 3. Launchpad Mini Mk3 Grid & Button Reference

![LaunchPad Layout](Layout.png)

The Launchpad Mini Mk3 uses a top control row (`Y = -1`), an 8x8 main pad grid (`X = 0..7`, `Y = 0..7`), and a right-hand column of scene/function buttons (`X = 8`, `Y = 0..7`).

### A. Top Control Row (`Y = -1`)
The behavior of the first four buttons (`X = 0..3`) adapts dynamically based on your currently selected sequence or active editing mode:

| Position | Default / Normal Mode | Scanner Mode (`type: scanner`) | Static Color Edit Mode (`Static` active) |
| :--- | :--- | :--- | :--- |
| **`X=0, Y=-1`** | **Clear All:** Resets all sequences, stops playback, turns switches off, and selects Sequence 1. | **Short Press:** Nudges scanner position **Up**.<br>**Long Press (>1s):** **Clear All** (GUI button clears immediately). | **Clear:** Clears static selection. |
| **`X=1, Y=-1`** | Unused | **Pan/Tilt Down Arrow:** Nudges scanner position **Down**. | **Edit Red (`R`):** Adjusts the Red channel component of the selected static fixture. |
| **`X=2, Y=-1`** | Unused | **Pan/Tilt Left Arrow:** Nudges scanner position **Left**. | **Edit Green (`G`):** Adjusts the Green channel component of the selected static fixture. |
| **`X=3, Y=-1`** | Unused | **Pan/Tilt Right Arrow:** Nudges scanner position **Right**. | **Edit Blue (`B`):** Adjusts the Blue channel component of the selected static fixture. |
| **`X=4, Y=-1`** | **Sound Sensitivity Up:** Increases 800Hz audio trigger sensitivity. | Same | Same |
| **`X=5, Y=-1`** | **Sound Sensitivity Down:** Decreases 800Hz audio trigger sensitivity. | Same | Same |
| **`X=6, Y=-1`** | **Master Brightness Down:** Decreases global DMX brightness and pad lamp intensity. | Same | Same |
| **`X=7, Y=-1`** | **Master Brightness Up:** Increases global DMX brightness and pad lamp intensity. | Same | Same |

*(In the desktop GUI top bar, dedicated icons also provide **Open Project**, **Save Project**, **Fixture Editor**, and **Settings** to inspect connected Universe 1 & 2 DMX interfaces, Launchpad, and Microphone devices, or swap active DMX universes.)*

---

### B. Main Grid Rows `Y = 0..3` — Sequences, Switches & Flash
In **Normal Mode** (and Shutter Chaser display mode), rows `Y = 0` through `Y = 3` represent your fixture banks (up to **8 logical sequencer channels** per bank):
* **Row `Y=0` (Sequence 1):** Front-of-House (FOH) RGB fixtures (8 sequencer channels across `X = 0..7`).
* **Row `Y=1` (Sequence 2):** RGB Uplighters / Multi-Fixture LED bars (8 sequencer channels across `X = 0..7`).
* **Row `Y=2` (Sequence 3 & Hidden Sequence 4):** Moving Heads / Scanners (up to 8 fixtures), plus an underlying 8-way lamp/shutter chaser (**Sequence 4**).
* **Row `Y=3` (Sequence 5 — Switch Bank):** Up to 8 discrete switch/relay fixtures (e.g., projectors, haze machines). Pressing a pad (`X = 0..7, Y = 3`) cycles that switch through its defined YAML states.
* **Momentary Flash (`X = 0..7, Y = 0..2`):** Pressing and holding any pad on an RGB or Scanner sequence row in Normal/Chaser mode **flashes** that fixture channel using the current color pattern until you release the pad.

---

### C. Main Grid Rows `Y = 4..6` — Scene Presets (23 Slots) & Freeze
The lower three rows store complete lighting scenes (**Presets**), functioning like car radio presets:
* **Presets (`X = 0..7, Y = 4..5` and `X = 0..6, Y = 6` — 23 total slots):**
  * **Short Press (Normal Mode):** Immediately recalls the saved preset's sequences, colors, switches, and speeds.
  * **Long Press (Normal Mode):** Deletes the stored preset from that slot.
  * **Press while Save Mode is Active:** Stores the current lighting state into that slot.
* **Freeze / Pause All (`X = 7, Y = 6` — Bottom-Right Pad of Preset Area):**
  * Pauses or unpauses all running sequences simultaneously (flashes Magenta/White when frozen).
  * If **Save Preset Mode** is active, pressing this pad cancels Save Mode without overwriting a preset.

---

### D. Bottom Control Row (`Y = 7`) — Sequence Modifiers
When the RGB Color Picker is closed, the bottom 8 pads (`X = 0..7, Y = 7`, lit Cyan) modify the currently selected sequence:
* **`X=0, Y=7` / `X=1, Y=7`:** **Speed Down / Speed Up** — Decreases or increases chase step rate.
* **`X=2, Y=7` / `X=3, Y=7`:** **Shift Down / Shift Up** — Adjusts pattern phase offset across fixtures.
* **`X=4, Y=7` / `X=5, Y=7`:** **Size Down / Size Up** — Adjusts chase width or scanner movement amplitude.
* **`X=6, Y=7` / `X=7, Y=7`:** **Fade Down / Fade Up** — Decreases or increases crossfade smoothness between steps.

---

### E. Right-Hand Control Column (`X = 8, Y = 0..7`)
The rightmost vertical column controls sequence selection and master overrides:
* **`X=8, Y=0`:** **Select Sequence 1** (FOH RGB).
* **`X=8, Y=1`:** **Select Sequence 2** (Uplighters RGB).
* **`X=8, Y=2`:** **Select Sequence 3** (Scanners / Moving Heads).
* **`X=8, Y=3` — Flood:** Toggles full-intensity white flood across fixtures.
* **`X=8, Y=4` — Save Preset Mode:** Arms preset saving so the next preset pad (`Y = 4..6`) pressed stores the current scene.
* **`X=8, Y=5` — Start / Stop Sequence:** Starts or stops playback for the currently selected sequence (ignored for `switch` sequences).
* **`X=8, Y=6` — Strobe:** Toggles strobe mode on the active sequence.
* **`X=8, Y=7` — Blackout:** Immediately cuts all DMX output across **both Universe 1 and Universe 2** to `0` while active.

---

## 4. Context-Sensitive & Editing Modes (`// S E L E C T` Use Cases)

Pressing or holding sequence pads unlocks deeper pattern, color, and fixture-state editing modes directly on the Launchpad grid:

1. **Pattern & Color Selection Mode:**
   * Selecting an active sequence lets you choose built-in chase patterns (e.g., bounce, sweep, alternate, sparkle) and sequence color palettes.
   * Opening the **RGB Color Picker** temporarily repurposes the bottom pads to dial in custom Red, Green, and Blue mixtures.
2. **Static Fixture Mode & Per-Fixture Enable/Disable:**
   * Toggling a sequence into **Static Mode** holds the current step or solid color without chasing.
   * Individual fixture pads (`X = 0..7`) on that sequence row can be toggled on or off so only selected fixtures illuminate.
3. **Sound-to-Light Triggering:**
   * Enabling **Music Trigger** advances sequence steps on 800Hz audio transients detected from the selected microphone/audio input, scaled by the sensitivity controls (`X=4..5, Y=-1`).
4. **Scanner / Moving-Head Targeting & Gobo Selection:**
   * When Sequence 3 (`type: scanner`) is active, the top-left arrows (`X=0..3, Y=-1`) nudge Pan/Tilt offsets in real time, and Gobo/Shutter presets defined in the fixture's YAML file can be stepped through.
5. **GUI Fixture & Channel Editor Shortcuts:**
   * **Fixture List Window:** Opens in a dedicated resizable window showing **ID**, **Name**, **Label**, **Number**, **Group**, **Uni (`1` or `2`)**, **DMX Address**, **Description**, and channel configuration buttons.
   * **Keyboard Shortcuts:** In modal dialogs and the Fixture List window, press **`Escape`** to **Cancel** and **`Return` / `Enter`** to **OK / Save**.

---

## 5. Configuring Fixtures, Dual Universes & YAML Files

Each project directory stores its configuration in human-readable YAML files:
* `fixtures.yaml` — Fixture patch list, DMX addresses, universe assignments, and channel definitions.
* `sequences.yaml` — Sequence types (`rgb`, `scanner`, `chaser`, `switch`), default speeds, and initial colors.
* `groups.yaml` & `labels.yaml` — Group names and pad display labels.
* `presets/` — Saved scene preset YAML files (`1.yaml` – `23.yaml`).

### A. Dual-Universe Patching (`universe: 1` or `2`)
* Every fixture has an explicit `universe` field (`1` or `2`).
* **Backward Compatibility:** If `universe` is omitted from an older v3.x `fixtures.yaml`, `dmxlights` automatically defaults it to **`1`**.
* **User-Controlled Routing:** Only the operator (via the **Uni** selector in the Fixture List UI or by editing `fixtures.yaml`) assigns a fixture to Universe 1 or Universe 2. Two fixtures on different universes can safely share the same DMX start address (for example, `universe: 1, address: 1` and `universe: 2, address: 1`).

### B. Mapping Multiple Fixtures & Multi-Segment Bars to the 8 Sequencer Channels
Every sequence group drives **8 logical sequencer channels (`1..8`)**:
* **Single-Cell Fixtures (`number: 1..8`):** `number` assigns the fixture to a sequencer channel slot (`1..8`). Multiple physical fixtures in the same group can share the same `number` (for example, `FOH PAR 1` at DMX `1` and `FOH XBRICK 1` at DMX `100` both using `number: 1`)—they fire together on Sequencer Channel 1 while sending DMX to their own universe and start address.
* **Multi-Segment LED Bars (`MultiFixtureDevice`):** Fixtures containing multiple numbered RGB zones (`Red1/Green1/Blue1` through `Red8/Green8/Blue8`, such as an 8-pixel Color Rail or DLB100) are automatically detected by `PopulateFixturesInfo`. All 8 segments map across Sequencer Channels `1..8`, and multiple 8-segment bars in the same group (such as `Uplighter1` at DMX `200` and `Uplighter4` at DMX `280`) mirror across the 8 sequencer channels in parallel.

### Example `fixtures.yaml` Entry
```yaml
fixtures:
  - id: 1
    name: FOH PAR 1
    label: PAR1
    number: 1
    description: Chauvet Slimpar 56 7 channel mode.
    type: rgb
    group: 1
    universe: 1
    address: 1
    channels:
      - number: 1
        name: Red1
      - number: 2
        name: Green1
      - number: 3
        name: Blue1
      - number: 7
        name: Dimmer

  - id: 2
    name: FOH PAR 2
    label: PAR2
    number: 2
    description: Chauvet Slimpar 56 7 channel mode.
    type: rgb
    group: 1
    universe: 2
    address: 1
    channels:
      - number: 1
        name: Red2
      - number: 2
        name: Green2
      - number: 3
        name: Blue2
      - number: 7
        name: Dimmer
```

---

## 6. Operator Troubleshooting

| Symptom | Cause | Resolution |
| :--- | :--- | :--- |
| **Universe 1 and Universe 2 cables are swapped** | macOS assigned `/dev/cu.usbserial-*` ports in reverse USB enumeration order. | Open **Settings** in the top GUI bar and switch the active/primary DMX universe (or swap the two USB cables). |
| **Second DMX adapter shows Disconnected** | USB cable unplugged or non-FTDI serial chip not matched. | Plug in the second FTDI adapter—the hot-plug watcher detects `/dev/cu.usbserial-*` devices automatically within ~2 seconds. |
| **No sound-to-light response** | macOS Microphone permission denied or wrong input selected. | Open **System Settings → Privacy & Security → Microphone**, enable **`dmxlights`**, and verify the audio device in **Settings**. |
| **Launchpad pads do not light up** | Launchpad Mini Mk3 not connected or DAW/Programmer mode not initialized. | Unplug and replug the Launchpad Mini Mk3 USB cable; the MIDI watcher reconnects automatically. |
| **Multi-fixture LED bar only lights pixel 1** | Fixture loaded without refreshing `FixtureInfo` or missing numbered `Red1..Red8` channels. | Ensure RGB channels are named `Red1/Green1/Blue1` through `Red8/Green8/Blue8` and save the Fixture List. |

---

# Part II: Developer & Build Guide

## 7. Architecture & Core Dependencies
`dmxlights` uses a concurrent Go channel-passing architecture separating UI, hardware I/O, and per-sequence playback goroutines:

* **`dmxlights.go`** — Application entry point; initializes Fyne GUI, loads YAML configs, binds DMX universes, starts hot-plug watchers, and spawns sequence goroutines.
* **`pkg/dmx`** — Dual-universe serial OpenDMX engine (`DMXController` & `DMXManager`), 250,000 baud 8N2 break/MAB framing, USB hot-plug watcher, blackout, and universe swapping.
* **`pkg/fixture`** — YAML fixture persistence, `PopulateFixturesInfo` capability detection, `MultiFixtureDevice` cell counting, and universe-aware `SetChannel` routing.
* **`pkg/sequence` & `pkg/commands`** — Per-sequence playback loops, chase step generation, command channel listeners, and dynamic per-fixture state management.
* **`pkg/pad` & `pkg/launchpad`** — Novation Launchpad Mini Mk3 SysEx/MIDI I/O, grid coordinate mapping, and button lamp state management.
* **`pkg/gui`, `pkg/editor`, `pkg/buttons`** — Fyne v2 desktop UI, standalone Fixture List window, Channel Config modal, and canvas keyboard bindings.
* **`pkg/sound`** — PortAudio microphone capture and 800Hz beat/transient trigger detection.

### Core Go Dependencies
* `fyne.io/fyne/v2` — Cross-platform native Go GUI toolkit.
* `github.com/scgolang/midi` — CoreMIDI integration for Novation Launchpad Mini Mk3.
* `github.com/gordonklaus/portaudio` — Audio capture for sound-reactive triggers.
* `gopkg.in/yaml.v2` / `yaml.v3` — Project, sequence, and fixture configuration serialization.

---

## 8. macOS Toolchain Setup (`arm64` & `x86_64`)
1. **Install Xcode Command Line Tools:**
   ```bash
   xcode-select --install
   ```
2. **Install Go (1.21+ recommended) and PortAudio via Homebrew:**
   ```bash
   brew install go portaudio pkg-config
   ```
3. **Create a Self-Signed Code-Signing Certificate (for local `.app` bundles):**
   * Open **Keychain Access → Certificate Assistant → Create a Certificate**.
   * Name it **`dmxlights`**, set Identity Type to **Self Signed Root**, and Certificate Type to **Code Signing**.

---

## 9. Serial DMX Driver & Legacy Catalina Notes
* **Current Native Serial OpenDMX (`pkg/dmx`):** Version 4.0 communicates directly with macOS `/dev/cu.usbserial-*` FTDI serial devices using native `termios` (`250000` baud, 8N2, `TIOCSBRK`/`TIOCCBRK` break signaling). This eliminates the legacy `libusb` kernel-extension conflicts (`com.apple.driver.AppleUSBFTDI`) on modern Apple Silicon and Intel macOS releases.
* **Legacy Catalina (`10.15.7`) `libusb` Note:** Older v2.x/v3.x builds that used `github.com/oliread/usbdmx/ft232` required unloading `AppleUSBFTDI` and placing a non-hardened `libusb-1.0.0.dylib` in `/opt/local/lib/`. Those workarounds are no longer needed with the v4.0 serial DMX driver.

---

## 10. Building, Testing & Packaging (`Makefile`)
Run all commands from the repository root:

* **Build Binary:**
  ```bash
  go build -o dmxlights .
  ```
* **Run Full Unit Test Suite (`20` packages):**
  ```bash
  make test
  ```
* **Package & Code-Sign macOS `.app` Bundle:**
  ```bash
  make deploy
  ```
  Copy the resulting `dmxlights.app` into `/Applications` before launching so macOS persists Microphone permissions across updates.
