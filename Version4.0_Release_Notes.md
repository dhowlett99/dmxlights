# dmxlights Version 4.0 Release Notes

## Introduction

DMX lights is a Open Source Project to control DMX light fixtures. It is designed for the small to medium mobile disco rig or band and be very easy to setup and use.

Firstly we use the Novation Launchpad Mini (Mk3) as the control surface and a cheap FTDI RS422 controller as the interface for the DMX lights.

Second design goal was to do away with having to have a large fixture library, with DMX lights you simply add the description of what channels do what to a simple text file. But in this version we introduce the ability to save and recall these configurations from a text file.

As of versions 4.0 of dmxlights we now support ...

This version of DMX Lights was developed on macOS 10.15.7 (19H2026)

## New in Version 4.0

* Now building on macOS Tahoe 26.6.2 (build 25G83) and Macbook Air M5 arm64
* Support for the new Fyne threading model in v2.8.2
* Ability to save and restore a fixture config by name
* Throttle Fix to stop overrunning Launchpad
* Native macOS Serial Multi-OpenDMX Driver - Replaced the raw libusb USB driver (oliread/usbdmx) with a native macOS serial port implementation that communicates directly through Apple's built-in FTDI Virtual COM Port driver (/dev/cu.usbserial-A50285BI).
Instead of fighting macOS for low-level control of the USB hardware, dmxlights now works with macOS's built-in driver as a high-speed serial port. Zero libusb / kextunload Dependencies: Replaced the legacy libusb FTDI implementation with a native macOS Darwin serial driver (pkg/dmx) communicating directly with /dev/cu.usbserial-* devices via native ioctl calls (250,000 baud, 8N2, hardware BREAK and MAB timing).
• Automatic Discovery & Hot-Plug Watcher: Connected FTDI OpenDMX interfaces are automatically discovered at startup and bound to Universe 1 and Universe 2, with a background hot-plug watcher that detects and binds interfaces plugged in while the app is running.
• Non-Blocking Disconnect Recovery: Serial port writes and flushes run in non-blocking mode (O_NONBLOCK / TIOCFLUSH) so unplugging a cable mid-show never stalls the UI or audio engine, and interfaces automatically reconnect once plugged back in.
* support for hot plugging / auto reconnect for dmx controller interface.
* Bug fix for flash buttons, when in static mode we flash between white and the color of the static scene. Reset now switches off static properly and clears out the off color back to black.
* support for hot plugging / auto reconnect for Novation Launchpad.
* Bug fix to static fades of different brightness of the same color.
* Bug fix make Tilt, Pan, Sensitivity and Master into buttons to match bottom buttons.
* Dual-Universe DMX512 Support (1,024 Channels) Simultaneous Two-Universe Output: dmxlights now supports running two independent DMX512 universes (Universe 1 and Universe 2, 512 channels each) concurrently across two USB-to-DMX interfaces.
* Per-Fixture Universe Addressing: Fixtures now support an optional universe property (1 or 2, defaulting to 1 for full backwards compatibility with existing project YAML files) alongside standard 1–512 DMX channel addressing.
* Settings UI Improvements Live Universe Port Assignment: Added Universe 1 interface selection and live Universe 2 connection status monitoring in the Settings dialog Zero-Flicker In-Memory Universe Swapping: Switching the primary interface in Settings swaps Universe 1 and Universe 2 mappings in memory without closing or resetting active serial connections—ideal for clone FTDI adapters that share identical factory serial numbers.

## DMX Driver

![image](UsbDriverChanges.png)

## macOS Changes

 You migrated your macOS development environment from an outdated Intel (x86_64) toolchain to a native Apple Silicon (arm64) setup and updated your Xcode Command Line Tools.

1. Go Toolchain Migration (amd64 → arm64)

• Uninstalled Intel Go: Removed the legacy Intel Go installation at /usr/local/go and cleared its system receipt.
• Installed Native Apple Silicon Go: Installed the native darwin/arm64 Go compiler via Homebrew (/opt/homebrew/bin/go).
• Cleaned Environment Variables: Removed hardcoded GOROOT=/usr/local/go and old /usr/local/go/bin PATH overrides from your Bash configuration (~/.bash_profile), cleared go env -u GOROOT, and refreshed Bash's command cache (hash -r).

2.Homebrew & Linker Configuration (CGO_LDFLAGS & codesign)

• Switched Library Paths to /opt/homebrew: Updated your Makefile and shell environment to point PKG_CONFIG_PATH and CGO_LDFLAGS to /opt/homebrew/lib instead of the old Intel /usr/local Homebrew directory so cgo links against the arm64 libportaudio.dylib.
• Set Deployment Target: Configured CGO_LDFLAGS with -mmacosx-version-min=26.0 (without literal quotes in the Makefile) to match your macOS SDK version.
• Updated codesign Path: Changed the codesign --remove-signature target in your Makefile from /usr/local/opt/portaudio/... to /opt/homebrew/opt/portaudio/lib/libportaudio.2.dylib.
• Configured VS Code: Added CGO_LDFLAGS to go.testEnvVars in VS Code's settings.json so GUI test runs inherit the same linker flags.

3.Xcode Command Line Tools Update

• Reinstalled Command Line Tools: Removed the outdated /Library/Developer/CommandLineTools (which lacked modern Security framework symbols like SecTrustCopyCertificateChain) and installed the updated macOS SDK via xcode-select --install.

## Summary of Improvements to Makefile

• Added -Wl,-no_warn_duplicate_libraries on arm64 so make build and make test produce zero linker warnings.
• Dynamic PORTAUDIO_DYLIB & PKG_CONFIG_PATH inside the arm64 / x86_64 blocks so both architectures work without duplicating variables at the top.
• Resolved GOPATH dynamically via $(shell go env GOPATH) so fyne is always found during make deploy.
• Updated login.keychain to $(HOME)/Library/Keychains/login.keychain-db (modern macOS uses .keychain-db by default).

## Known Problems

## Dependances

* The fyne toolkit for creating graphical apps for desktop, mobile and web. [fyne.io](https://fyne.io)
* Based on [fyne 2.8.2](fyne.io/fyne/v2 v2.8.2)
* A simple MIDI package for Go. Currently only supports Linux and Mac. [github.com/scgolang/midi](https://github.com/scgolang/midi)
* Interface to the PortAudio audio I/O library. [github.com/gordonklaus/portaudio](https://github.com/gordonklaus/portaudio)
* PortAudio is a free, cross-platform, open-source, audio I/O library. [www.portaudio.com](https://www.portaudio.com/)

The Launchpad interface has been inspired by work done by [github.com/scgolang/launchpad](https://github.com/scgolang/launchpad)
and [github.com/rakyll/launchpad](https://github.com/rakyll/launchpad)

## Shared Libraries Used

``` sh
 otool -L ./dmxlights
```
