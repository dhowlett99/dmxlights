# Version 4.0 Acceptance Test Checklist organized by functional area so you can systematically verify every hardware, sequencer, UI, and packaging feature before releasing

## 1. Hardware Discovery & Hot-Plug Recovery

* Cold Boot (All Connected): Launch with both FTDI DMX adapters (Universe 1 & 2), the Novation Launchpad Mini MK3, and an audio input connected; verify all devices bind automatically and the Launchpad enters Programmer mode with full grid LEDs lit.
* Cold Boot (No Hardware): Launch with all USB devices unplugged; verify the app opens cleanly in GUI-only mode without stalls or error dialogs.
* DMX Adapter Hot-Plug / Unplug: Unplug Universe 1 or Universe 2 mid-show while sequences are running; verify zero UI freeze, zero audio trigger stall, and automatic reconnection + DMX resumption when plugged back in.
* Launchpad Hot-Plug / Unplug: Unplug the Launchpad Mini MK3 mid-show and plug it back in; verify MIDINotification triggers auto-reconnect, Programmer mode re-engages, and all active sequence, switch, and preset LEDs repaint accurately.
* Audio Input Switching: Open Settings, switch the audio input device, press Return/OK, and verify CoreAudio restarts cleanly on the new input without dropping sound-reactive triggers.

## 2. Dual-Universe DMX512 Output (1,024 Channels)

* Independent Universe Routing: Patch fixtures on Universe 1 and Universe 2 (including overlapping channel numbers like Ch 1–8 on both universes) and verify commands on Universe 1 never bleed into Universe 2.
* Live Universe Swap (Settings): Swap Universe 1 and Universe 2 FTDI ports in the Settings modal and confirm zero flicker and immediate DMX output on the reassigned adapter.
* Legacy v3.x YAML Compatibility: Open a v3.x project .yaml file lacking explicit universe: fields and verify all fixtures default to Universe 1.

## 3. RGB Sequences, Patterns & Static Scenes

* All 8 RGB Patterns: Run Chase, Flash, RGB, Pairs, Inward, ColorChase, MultiColor, and VU across sequences 0 and 1; verify smooth fades, speed, size, and shift controls.
* Direction & Bounce Modes: Cycle Forward, Reverse, and Bounce on an RGB sequence and verify clean step transitions without stuck lamps.
* Static Scene Isolation (stepClearFixture Fix): Set a static scene on Sequence 1, start and stop Sequence 2 (or 3), and verify Sequence 1's static DMX output, GUI buttons, and Launchpad LEDs remain completely intact.
* Static Color Picker & Brightness Fades: Edit individual and all-fixture static colors, adjust brightness levels of the same color, and verify smooth DMX dimming.
* Non-Blocking Static Flash: Click the GUI Flash button in static mode and verify the white flash renders immediately without freezing the UI for 2 seconds.
* Multi-Fixture Devices (> 8 Sub-Fixtures): Test a MultiFixtureDevice with more than 8 RGB cells (Red1..Red8+) and confirm all DMX channels update without out-of-bounds errors or stray LED writes.

## 4. Scanner Sequences & Hidden Shutter Chaser (Sequence 4)

* All Scanner Patterns: Test Circle, SawTooth, UpDown, and LeftRight at small, medium, and maximum Size (0..255) and extreme Pan/Tilt offsets (0 and 255); verify smooth movement with zero DMX wraparound (< 0 or > 255).
* Pan & Tilt Arrows (GUI & Launchpad): Adjust Pan (Left/Right) and Tilt (Up/Down) from both the Launchpad top row and GUI buttons; verify live offset updates.
* GUI & Launchpad Long-Press Clear / Tilt Parity: In scanner mode, verify a short click (< 1s) on the top-left button steps Tilt, while a click-and-hold (> 1s) triggers FullClear in both the GUI and on the Launchpad.
* Scanner Color Wheel & Gobo Selection: Select a scanner fixture and change its Color Wheel and Gobo; verify exact DMX channel values match the fixture definition.
* Hidden Shutter Chaser (Sequence 4): Enable the shutter chaser underneath Sequence 2 (Scanners); verify scanner lamps chase while heads move, and confirm stopping/clearing the chaser never turns row 4 (Presets) black.

## 5. Switches (Row 3), Presets (Row 4–6) & Global Controls

* Switch Sequence Isolation (Row 3): Trigger Static, Chase, and Control switches (e.g. DiscoBall, Booth Red, Helix), switch between sequences, and open/close the RGB/Static color pickers; verify row 3 switch labels (SW1..SW8) and LEDs never vanish or get overwritten.
* Preset Save, Recall & Delete (Rows 4–6): Save a multi-sequence + switch state to a preset, clear the board, recall the preset, and delete a preset; verify row 4 preset labels and colors persist under heavy sequence load.
* Global Show Controls: Test Flood, Strobe (and strobe speed), Freeze / Pause All, Blackout, Master Brightness, and Sound Sensitivity (plus fine gain) from both the GUI and Launchpad.
* Heavy Load Stress Test: Run Sequence 0 (RGB), Sequence 1 (RGB), Sequence 2 (Scanner), Sequence 4 (Shutter Chaser), and active Row 3 Switches simultaneously at high speed with sound triggers active; confirm zero dropped Launchpad LEDs, intact row 3/4 labels, and steady DMX frame timing.

## 6. Fixture Editor, Project Management & Packaging

* Fixture & Channel Config Editor: Add, edit, reorder, and delete fixtures; verify Uni (1/2) selection, scrollable channel list, pinned action buttons, Return (Save/OK), and Escape (Cancel) shortcuts.
* Fixture Templates: Save a fixture configuration as a named template, create a new fixture from that template, and confirm all channels, colors, and gobos populate accurately.
* Project Open / Save & Unsaved Changes Guard: Save a project .yaml, modify settings, attempt to quit to verify the Are You Sure prompt, then reload the saved .yaml.
* Build, Code Signing & .dmg Release: Run make test and make release, verify otool -L links only Apple system frameworks (zero Homebrew .dylib dependencies), mount the generated .dmg, and launch dmxlights.app cleanly from /Applications
