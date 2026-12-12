# DMX Lights (`dmxlights`) — Complete User & Developer Manual

**DMX Lights** (`dmxlights`) is an open-source macOS DMX512 lighting controller built for mobile DJs, live bands, and small-to-medium stage rigs. It pairs a **Novation Launchpad Mini Mk3** tactile grid with an affordable **FTDI USB-to-RS485 DMX adapter** (`vid=0403, pid=6001`), providing multi-sequence RGB chases, moving-head scanner patterns, sound-reactive triggers, and scene presets.

---

## Table of Contents

### Part I: End-User & Lighting Operator Guide
1. [Hardware Requirements](#1-hardware-requirements)
2. [Installation & First Launch](#2-installation--first-launch)
3. [Launchpad Mini Mk3 Grid & Button Reference](#3-launchpad-mini-mk3-grid--button-reference)
4. [Context-Sensitive & Editing Modes (`// S E L E C T` Use Cases)](#4-context-sensitive--editing-modes--s-e-l-e-c-t-use-cases)
5. [Configuring Fixtures & YAML Files](#5-configuring-fixtures--yaml-files)
6. [Operator Troubleshooting](#6-operator-troubleshooting)

### Part II: Developer & Build Guide
7. [Architecture & Core Dependencies](#7-architecture--core-dependencies)
8. [macOS Toolchain Setup (`arm64` & `x86_64`)](#8-macos-toolchain-setup-arm64--x86_64)
9. [Upstream Dependency Patches & Legacy Catalina Notes](#9-upstream-dependency-patches--legacy-catalina-notes)
10. [Building, Testing & Packaging (`Makefile`)](#10-building-testing--packaging-makefile)

---

# Part I: End-User & Lighting Operator Guide

## 1. Hardware Requirements
* **Computer:** Apple Mac (Apple Silicon or Intel).
* **Control Surface:** **Novation Launchpad Mini Mk3** via USB.
  > **Compatibility Note:** The Novation Launchpad X is **not** supported because it uses different SysEx commands and sends velocity messages that `dmxlights` does not process.
* **DMX Interface:** USB-to-RS485 TTL Serial Converter Adapter (**FTDI FT232RL 75176 Module_AM** or compatible `vid=0403, pid=6001` adapter).
* **Audio Input (Optional):** Built-in Mac microphone or USB audio interface for 800Hz sound-activated triggers.
* **Lighting Fixtures:** Standard 3-pin or 5-pin DMX512 fixtures (RGB PAR cans, uplighters, moving heads/scanners, relays/projectors).

---

## FTDI DMX Interface

FTDI Connector Wiring
![DMX Interface](./DMXInterfaceFTDIInterfaceWiring.png)

XLR Connector Wiring (rear view)
![XLR Connector Wiring](/DmxInterfaceWiringXLRSocket.png)

## 2. Installation & First Launch
1. **Install the App:** Copy `dmxlights.app` into your Mac's **`/Applications`** folder (and optionally drag it to your Dock).
2. **Connect Hardware:** Plug in your **Novation Launchpad Mini Mk3** and **FTDI DMX interface** via USB.
   > *Tip: If the FTDI adapter is disconnected, `dmxlights` will still start up cleanly in offline mode so you can edit projects and fixtures.*
3. **Grant Microphone Access:** On first launch, macOS will prompt: **`“dmxlights.app” would like to access the microphone`**. Click **OK** to enable sound-to-light triggering.

---

## 3. Launchpad Mini Mk3 Grid & Button Reference

![LaunchPad Layout](Layout.png)

The Launchpad Mini Mk3 uses a top control row (`Y = -1`), an 8×8 main pad grid (`X = 0..7`, `Y = 0..7`), and a right-hand column of scene/function buttons (`X = 8`, `Y = 0..7`).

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

*(In the desktop GUI top bar, dedicated icons also provide **Open Project**, **Save Project**, and **Settings** to inspect connected DMX, Launchpad, and Microphone devices.)*

---

### B. Main Grid Rows `Y = 0..3` — Sequences, Switches & Flash
In **Normal Mode** (and Shutter Chaser display mode), rows `Y = 0` through `Y = 3` represent your fixture banks:
* **Row `Y=0` (Sequence 1):** Front-of-House (FOH) RGB PAR cans (up to 8 fixtures across `X = 0..7`).
* **Row `Y=1` (Sequence 2):** RGB Uplighters (up to 8 fixtures).
* **Row `Y=2` (Sequence 3 & Hidden Sequence 4):** Moving Heads / Scanners (up to 8 fixtures), plus an underlying 8-way lamp/shutter chaser (**Sequence 4**).
* **Row `Y=3` (Sequence 5 — Switch Bank):** Up to 8 discrete switch/relay fixtures (e.g., projectors, haze machines). Pressing a pad (`X = 0..7, Y = 3`) cycles that switch through its defined YAML states.
* **Momentary Flash (`X = 0..7, Y = 0..2`):** Pressing and holding any pad on an RGB or Scanner sequence row in Normal/Chaser mode **flashes** that fixture using the current color pattern until you release the pad.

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
* **`X=8, Y=7` — Blackout:** Immediately cuts all DMX output to zero (`0`) across every fixture.

---

## 4. Context-Sensitive & Editing Modes (`// S E L E C T` Use Cases)

When you enter an editing or function mode on the active sequence, the main 8×8 grid (`X = 0..7`) dynamically remaps to serve that workflow:

1. **Function Keys Mode (`FUNCTION` / `CHASER_FUNCTION`):**
   * Pressing pads `X = 0..7` on the selected sequence row triggers sequence-level functions (Pattern selection, Bounce, Invert, Color selection, Static Gobo, Static Color mode, etc.).
2. **Fixture Enable / Disable Status Mode (`STATUS`):**
   * Pressing pads `X = 0..7` on rows `Y = 0..3` toggles individual fixtures **Enabled** or **Disabled** within the sequence without deleting them.
3. **Pattern Selection Mode (`EditPatternMode`):**
   * Pressing pads `X = 0..7` across the grid selects the active RGB chase pattern or scanner movement pattern.
4. **RGB Chase Color Picker (`ShowRGBColorPicker`):**
   * Rows `Y = 0..2` (`X = 0..7`) become a 24-pad color palette to pick chase colors for the active RGB sequence. *(Note: Bottom row `Y = 7` modifier keys are locked out while the RGB Color Picker is open.)*
5. **Scanner Color Selection (`Function5_Color` on Scanner Sequence):**
   * Pressing pads `X = 0..7` on the scanner row selects a color wheel preset. If **Fixture Selection Mode** is active first, you pick which individual scanner (`X = 0..7`) receives the color change.
6. **Scanner Gobo Selection (`Function6_Static_Gobo` on Scanner Sequence):**
   * Pressing pads `X = 0..7` on the scanner row selects a static gobo wheel preset (or selects the target scanner first when **Fixture Selection Mode** is enabled).
7. **Static Fixture & Static Color Editing (`EDIT_STATIC` / `EDIT_ALL_STATIC` / `CHASER_EDIT_STATIC`):**
   * **Step 1 (Select Static Fixture):** With Static mode active and the color picker closed, press a pad `X = 0..7` on the active sequence row to select which fixture(s) to edit.
Use code with caution.
• Step 2 (Pick Static Color): Once the Static Color Picker opens, press a pad in rows Y = 0..2 (X = 0..7) to assign a preset static color, or use top-row buttons X=1 (Red), X=2 (Green), and X=3 (Blue) to fine-tune the custom RGB mix.

5. Configuring Fixtures & YAML Files

Click the DMX Lights logo in the top-right corner of the GUI to open the built-in Fixture Editor, or edit YAML files directly.

Example RGB Fixture (fixtures.yaml)

```yaml
fixtures:
• name: FOH PAR
description: RGB PAR
type: rgb
address: 1
group: 1
channels:
	• number: 1
name: Red1
	• number: 2
name: Green1
	• number: 3
name: Blue1
```

Fixture & Channel Properties

• Fixture Fields: name (label), description, type (rgb, scanner, or switch), address (DMX start address 1–512), group (1–5), and channels.
• Channel Fields: number (relative DMX channel 1, 2, 3...), name (keyword), value (fixed 0–255 value when name: Static), maxDegrees, offset, and settings (named presets like Open: 255, Closed: 0, Strobe: 100).
• Supported Keywords:
	• RGB Fixtures: Red1–Red8, Green1–Green8, Blue1–Blue8 (mapped to fixture slots 1–8), Dimmer, Static.
	• Scanner Fixtures: Pan, FinePan, Tilt, FineTilt, Shutter, Gobo, Color, Master, Dimmer.

6. Operator Troubleshooting

• libusb: bad access [code -3] when connecting DMX:
macOS or FTDI serial drivers have claimed the USB device first. Unload them in Terminal:
  bash sudo kextunload -b com.FTDI.driver.FTDIUSBSerialDriver sudo kextunload -b com.apple.driver.AppleUSBFTDI   
• Fixtures Do Not Respond:
Check the Settings screen to verify both the FTDI DMX interface and Launchpad Mini Mk3 are connected, confirm Blackout (X=8, Y=7) is off, raise Master Brightness (X=7, Y=-1), and verify each fixture's physical DMX address and channel mode match your YAML file.

Part II: Developer & Build Guide


7. Architecture & Core Dependencies

dmxlights is written in Go with Cgo bindings to native macOS frameworks (AppKit, CoreMIDI, CoreAudio, IOKit, Security) and C libraries:
• GUI Toolkit: fyne.io/fyne/v2
• MIDI Surface: ://github.com
• USB DMX: ://github.com (gousb / libusb-1.0)
• Audio Trigger: ://github.com

8. macOS Toolchain Setup (arm64 & x86_64)

Ensure Go, Homebrew, and C dependencies match your Mac's architecture (Apple Silicon arm64 under /opt/homebrew or Intel x86_64 under /usr/local):
1. Install Xcode Command Line Tools:
   bash xcode-select --install    
2. Install Go & C Libraries via Homebrew (arm64):
   bash /opt/homebrew/bin/brew install go portaudio pkg-config libusb    
3. Configure Environment Variables: Ensure GOROOT is not hardcoded to /usr/local/go and export Cgo flags in ~/.zshrc or ~/.bash_profile:
   bash unset GOROOT go env -u GOROOT export PKG_CONFIG_PATH="/opt/homebrew/lib/pkgconfig" export CGO_CFLAGS="-I/opt/homebrew/include" export CGO_LDFLAGS="-L/opt/homebrew/lib -mmacosx-version-min=$(xcrun --show-sdk-version)"    

9. Upstream Dependency Patches & Legacy Catalina Notes

• Suppress libusb Timeout Messages: In ://github.com (handleEvents), call C.libusb_handle_events_timeout_completed without failing on routine polling timeouts.
• Offline Startup Check: In DMXController.Connect(), return fmt.Errorf("device not available") if OpenDeviceWithVIDPID returns device == nil so the app launches cleanly without hardware attached.
• macOS Catalina (10.15): Place the non-Security-linked libusb-1.0.0.dylib in /opt/local/lib/ so Dock-launched instances can claim the FTDI USB interface without root privileges.

10. Building, Testing & Packaging (Makefile)

Clone the repository:
bash git clone https://github.com cd dmxlights 

Make Target	Description
make build	Runs go mod tidy and builds the ./dmxlights binary.
make test	Runs Go unit tests across all packages (go list ./...) with coverage.
make certificate	Generates a self-signed dmxlights code-signing certificate and imports it into login.keychain-db.
make deploy	Re-signs libportaudio.2.dylib, packages dmxlights.app via fyne, patches Info.plist, code-signs the bundle with entitlements.plist, and copies default YAML presets/groups/sequences.
make legacy-build / make legacy-deploy	Compiles and packages with --tags legacy and JSON resources for older macOS systems.
make clean	Clears the Go build cache (go clean -cache).
