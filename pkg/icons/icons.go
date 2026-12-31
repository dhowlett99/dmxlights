// Copyright (C) 2022,2025 dhowlett99.
// Full-color embedded fixture icon library for sequence buttons and fixture configuration.

package icons

import (
	"fyne.io/fyne/v2"
)

var FixtureIconNames = []string{
	"None",
	"Par Can",
	"Derby",
	"Mirror Ball",
	"DJ Booth",
	"Projector",
	"Moving Head",
	"Scanner",
	"LED Bar (4 Dots)",
	"LED Bar (8 Dots)",
	"Strobe",
	"Laser",
	"Pinspot",
	"Smoke / Hazer",
}

var functionIconResources = map[string]fyne.Resource{
	"Func Pattern": fyne.NewStaticResource("func_pattern.svg", []byte(`<svg xmlns="http://w3.org" viewBox="0 0 64 64">
  <rect x="10" y="10" width="18" height="18" rx="3" fill="#FF5252" stroke="#111111" stroke-width="2"/>
  <rect x="36" y="10" width="18" height="18" rx="3" fill="#FFD740" stroke="#111111" stroke-width="2"/>
  <rect x="10" y="36" width="18" height="18" rx="3" fill="#69F0AE" stroke="#111111" stroke-width="2"/>
  <rect x="36" y="36" width="18" height="18" rx="3" fill="#40C4FF" stroke="#111111" stroke-width="2"/>
</svg>`)),

	"Func Auto Color": fyne.NewStaticResource("func_auto_color.svg", []byte(`<svg xmlns="http://w3.org" viewBox="0 0 64 64">
  <circle cx="32" cy="22" r="12" fill="#FF5252" stroke="#111111" stroke-width="2"/>
  <circle cx="23" cy="39" r="12" fill="#69F0AE" stroke="#111111" stroke-width="2"/>
  <circle cx="41" cy="39" r="12" fill="#40C4FF" stroke="#111111" stroke-width="2"/>
</svg>`)),

	"Func Auto Pattern": fyne.NewStaticResource("func_auto_pattern.svg", []byte(`<svg xmlns="http://w3.org" viewBox="0 0 64 64">
  <path d="M16 24 A18 18 0 0 1 48 20" fill="none" stroke="#263238" stroke-width="4" stroke-linecap="round"/>
  <polygon points="48,12 56,22 44,24" fill="#FF9100" stroke="#111111" stroke-width="1.5"/>
  <path d="M48 40 A18 18 0 0 1 16 44" fill="none" stroke="#263238" stroke-width="4" stroke-linecap="round"/>
  <polygon points="16,52 8,42 20,40" fill="#00E5FF" stroke="#111111" stroke-width="1.5"/>
  <rect x="25" y="25" width="14" height="14" rx="3" fill="#FFD740" stroke="#111111" stroke-width="2"/>
</svg>`)),

	"Func Forward": fyne.NewStaticResource("func_forward.svg", []byte(`<svg xmlns="http://w3.org" viewBox="0 0 64 64">
  <path d="M10 26 L36 26 L36 14 L56 32 L36 50 L36 38 L10 38 Z" fill="#69F0AE" stroke="#111111" stroke-width="2.5" stroke-linejoin="round"/>
</svg>`)),

	"Func Reverse": fyne.NewStaticResource("func_reverse.svg", []byte(`<svg xmlns="http://w3.org" viewBox="0 0 64 64">
  <path d="M54 26 L28 26 L28 14 L8 32 L28 50 L28 38 L54 38 Z" fill="#FF4081" stroke="#111111" stroke-width="2.5" stroke-linejoin="round"/>
</svg>`)),

	"Func Bounce": fyne.NewStaticResource("func_bounce.svg", []byte(`<svg xmlns="http://w3.org" viewBox="0 0 64 64">
  <path d="M22 16 L8 32 L22 48 L22 38 L42 38 L42 48 L56 32 L42 16 L42 26 L22 26 Z" fill="#E040FB" stroke="#111111" stroke-width="2.5" stroke-linejoin="round"/>
</svg>`)),

	"Func Color": fyne.NewStaticResource("func_color.svg", []byte(`<svg xmlns="http://w3.org" viewBox="0 0 64 64">
  <circle cx="32" cy="32" r="22" fill="#FFFFFF" stroke="#111111" stroke-width="2.5"/>
  <path d="M32 32 L32 10 A22 22 0 0 1 51 43 Z" fill="#FF5252"/>
  <path d="M32 32 L51 43 A22 22 0 0 1 13 43 Z" fill="#69F0AE"/>
  <path d="M32 32 L13 43 A22 22 0 0 1 32 10 Z" fill="#40C4FF"/>
  <circle cx="32" cy="32" r="7" fill="#263238" stroke="#111111" stroke-width="2"/>
</svg>`)),

	"Func Static": fyne.NewStaticResource("func_static.svg", []byte(`<svg xmlns="http://w3.org" viewBox="0 0 64 64">
  <rect x="12" y="12" width="40" height="40" rx="6" fill="#FF9100" stroke="#111111" stroke-width="2.5"/>
  <circle cx="32" cy="32" r="10" fill="#FFF59D" stroke="#111111" stroke-width="2"/>
</svg>`)),

	"Func Gobo": fyne.NewStaticResource("func_gobo.svg", []byte(`<svg xmlns="http://w3.org" viewBox="0 0 64 64">
  <circle cx="32" cy="32" r="22" fill="#37474F" stroke="#111111" stroke-width="2.5"/>
  <circle cx="32" cy="18" r="4" fill="#00E5FF"/>
  <circle cx="32" cy="46" r="4" fill="#00E5FF"/>
  <circle cx="18" cy="32" r="4" fill="#00E5FF"/>
  <circle cx="46" cy="32" r="4" fill="#00E5FF"/>
  <circle cx="32" cy="32" r="5" fill="#FFD740"/>
</svg>`)),

	"Func Invert": fyne.NewStaticResource("func_invert.svg", []byte(`<svg xmlns="http://w3.org" viewBox="0 0 64 64">
  <circle cx="32" cy="32" r="22" fill="#ECEFF1" stroke="#111111" stroke-width="2.5"/>
  <path d="M32 10 A22 22 0 0 1 32 54 Z" fill="#263238"/>
</svg>`)),

	"Func Shutter Chaser": fyne.NewStaticResource("func_shutter_chaser.svg", []byte(`<svg xmlns="http://w3.org" viewBox="0 0 64 64">
  <rect x="10" y="14" width="44" height="36" rx="5" fill="#263238" stroke="#111111" stroke-width="2"/>
  <path d="M35 16 L23 34 L31 34 L27 50 L43 30 L34 30 Z" fill="#FFD600" stroke="#111111" stroke-width="1.5"/>
</svg>`)),

	"Func Music": fyne.NewStaticResource("func_music.svg", []byte(`<svg xmlns="http://w3.org" viewBox="0 0 64 64">
  <path d="M24 44 L24 14 L50 10 L50 40" fill="none" stroke="#111111" stroke-width="4" stroke-linecap="round" stroke-linejoin="round"/>
  <path d="M24 22 L50 18" stroke="#FF4081" stroke-width="4"/>
  <circle cx="18" cy="46" r="7" fill="#FF4081" stroke="#111111" stroke-width="2"/>
  <circle cx="44" cy="42" r="7" fill="#00E5FF" stroke="#111111" stroke-width="2"/>
</svg>`)),
}

var iconResources = map[string]fyne.Resource{
	"Par Can": fyne.NewStaticResource("par_can.svg", []byte(`<svg xmlns="http://w3.org" viewBox="0 0 64 64">
  <path d="M18 36 L8 58 L56 58 L46 36 Z" fill="#FFD54F"/>
  <rect x="20" y="10" width="24" height="25" rx="4" fill="#37474F" stroke="#111111" stroke-width="2"/>
  <ellipse cx="32" cy="35" rx="13" ry="4" fill="#FF7043" stroke="#111111" stroke-width="1.5"/>
  <path d="M13 15 L13 27 M51 15 L51 27 M13 21 L20 21 M44 21 L51 21" stroke="#CFD8DC" stroke-width="3" stroke-linecap="round"/>
</svg>`)),

	"Derby": fyne.NewStaticResource("derby.svg", []byte(`<svg xmlns="http://w3.org" viewBox="0 0 64 64">
  <path d="M20 30 L8 56" stroke="#FF5252" stroke-width="3" stroke-linecap="round"/>
  <path d="M20 30 L28 58" stroke="#69F0AE" stroke-width="3" stroke-linecap="round"/>
  <path d="M32 32 L18 58" stroke="#40C4FF" stroke-width="3" stroke-linecap="round"/>
  <path d="M32 32 L46 58" stroke="#FF5252" stroke-width="3" stroke-linecap="round"/>
  <path d="M44 30 L36 58" stroke="#69F0AE" stroke-width="3" stroke-linecap="round"/>
  <path d="M44 30 L56 56" stroke="#40C4FF" stroke-width="3" stroke-linecap="round"/>
  <path d="M15 12 L49 12 L55 27 C42 36 22 36 9 27 Z" fill="#263238" stroke="#111111" stroke-width="2"/>
  <circle cx="20" cy="27" r="3" fill="#FF5252"/>
  <circle cx="32" cy="29" r="3" fill="#69F0AE"/>
  <circle cx="44" cy="27" r="3" fill="#40C4FF"/>
</svg>`)),

	"Mirror Ball": fyne.NewStaticResource("mirror_ball.svg", []byte(`<svg xmlns="http://w3.org" viewBox="0 0 64 64">
  <rect x="27" y="4" width="10" height="6" rx="2" fill="#455A64" stroke="#111111" stroke-width="1.5"/>
  <line x1="32" y1="10" x2="32" y2="16" stroke="#CFD8DC" stroke-width="2.5"/>
  <circle cx="32" cy="35" r="18" fill="#B0BEC5" stroke="#111111" stroke-width="2"/>
  <path d="M14 35 L50 35 M16 27 L48 27 M16 43 L48 43 M32 17 L32 53 M24 19 C21 29, 21 41, 24 51 M40 19 C43 29, 43 41, 40 51" fill="none" stroke="#37474F" stroke-width="1.8"/>
  <rect x="25" y="27" width="6" height="7" fill="#FFFFFF"/>
  <rect x="33" y="36" width="6" height="6" fill="#E0F7FA"/>
  <path d="M10 15 L12 19 L16 21 L12 23 L10 27 L8 23 L4 21 L8 19 Z" fill="#FFF59D" stroke="#111111" stroke-width="1"/>
  <path d="M54 42 L55.5 45 L58.5 46.5 L55.5 48 L54 51 L52.5 48 L49.5 46.5 L52.5 45 Z" fill="#80DEEA" stroke="#111111" stroke-width="1"/>
</svg>`)),

	"DJ Booth": fyne.NewStaticResource("dj_booth.svg", []byte(`<svg xmlns="http://w3.org" viewBox="0 0 64 64">
  <rect x="6" y="30" width="52" height="26" rx="3" fill="#263238" stroke="#111111" stroke-width="2"/>
  <rect x="10" y="34" width="44" height="18" rx="2" fill="#00E5FF"/>
  <path d="M12 36 L52 36" stroke="#FF4081" stroke-width="3" stroke-linecap="round"/>
  <path d="M12 50 L52 50" stroke="#FFD740" stroke-width="3" stroke-linecap="round"/>
  <rect x="10" y="22" width="16" height="8" rx="2" fill="#37474F" stroke="#111111" stroke-width="1.5"/>
  <circle cx="18" cy="26" r="3" fill="#CFD8DC"/>
  <rect x="27" y="21" width="10" height="9" rx="1.5" fill="#455A64" stroke="#111111" stroke-width="1.5"/>
  <circle cx="30" cy="24" r="1" fill="#FF5252"/>
  <circle cx="34" cy="24" r="1" fill="#69F0AE"/>
  <line x1="30" y1="28" x2="34" y2="28" stroke="#FFFFFF" stroke-width="1.5"/>
  <rect x="38" y="22" width="16" height="8" rx="2" fill="#37474F" stroke="#111111" stroke-width="1.5"/>
  <circle cx="46" cy="26" r="3" fill="#CFD8DC"/>
</svg>`)),

	"Projector": fyne.NewStaticResource("projector.svg", []byte(`<svg xmlns="http://w3.org" viewBox="0 0 64 64">
  <path d="M40 24 L60 12 L60 52 L40 40 Z" fill="#80DEEA"/>
  <rect x="6" y="20" width="32" height="24" rx="4" fill="#37474F" stroke="#111111" stroke-width="2"/>
  <rect x="36" y="25" width="7" height="14" rx="2" fill="#263238" stroke="#111111" stroke-width="1.5"/>
  <ellipse cx="43" cy="32" rx="2.5" ry="6" fill="#00E5FF"/>
  <line x1="12" y1="26" x2="24" y2="26" stroke="#90A4AE" stroke-width="2" stroke-linecap="round"/>
  <line x1="12" y1="31" x2="24" y2="31" stroke="#90A4AE" stroke-width="2" stroke-linecap="round"/>
  <circle cx="14" cy="38" r="2" fill="#69F0AE"/>
  <circle cx="20" cy="38" r="2" fill="#FFD740"/>
</svg>`)),

	"Moving Head": fyne.NewStaticResource("moving_head.svg", []byte(`<svg xmlns="http://w3.org" viewBox="0 0 64 64">
  <path d="M24 16 L16 4 L48 4 L40 16 Z" fill="#4FC3F7"/>
  <rect x="16" y="48" width="32" height="8" rx="3" fill="#263238" stroke="#111111" stroke-width="2"/>
  <path d="M20 48 L20 26 C20 20 44 20 44 26 L44 48" fill="none" stroke="#546E7A" stroke-width="4" stroke-linecap="round"/>
  <circle cx="32" cy="24" r="10" fill="#37474F" stroke="#111111" stroke-width="2"/>
  <circle cx="32" cy="24" r="5" fill="#29B6F6"/>
</svg>`)),

	"Scanner": fyne.NewStaticResource("scanner.svg", []byte(`<svg xmlns="http://w3.org" viewBox="0 0 64 64">
  <path d="M44 24 L59 48 L33 54 Z" fill="#BA68C8"/>
  <rect x="10" y="14" width="22" height="32" rx="4" fill="#263238" stroke="#111111" stroke-width="2"/>
  <path d="M35 22 L48 11 L52 15 L39 27 Z" fill="#90A4AE" stroke="#111111" stroke-width="1.5"/>
  <circle cx="21" cy="24" r="4.5" fill="#E040FB"/>
</svg>`)),

	"LED Bar (4 Dots)": fyne.NewStaticResource("led_bar_4.svg", []byte(`<svg xmlns="http://w3.org" viewBox="0 0 64 64">
  <path d="M10 38 L6 56 L58 56 L54 38 Z" fill="#81D4FA"/>
  <rect x="6" y="21" width="52" height="15" rx="4" fill="#263238" stroke="#111111" stroke-width="2"/>
  <circle cx="14" cy="28.5" r="4" fill="#FF5252"/>
  <circle cx="26" cy="28.5" r="4" fill="#FFD740"/>
  <circle cx="38" cy="28.5" r="4" fill="#69F0AE"/>
  <circle cx="50" cy="28.5" r="4" fill="#40C4FF"/>
</svg>`)),

	"LED Bar (8 Dots)": fyne.NewStaticResource("led_bar_8.svg", []byte(`<svg xmlns="http://w3.org" viewBox="0 0 64 64">
  <path d="M8 38 L4 56 L60 56 L56 38 Z" fill="#81D4FA"/>
  <rect x="4" y="22" width="56" height="14" rx="3.5" fill="#263238" stroke="#111111" stroke-width="2"/>
  <circle cx="10.5" cy="29" r="2.3" fill="#FF5252"/>
  <circle cx="16.6" cy="29" r="2.3" fill="#FF9100"/>
  <circle cx="22.8" cy="29" r="2.3" fill="#FFD740"/>
  <circle cx="28.9" cy="29" r="2.3" fill="#69F0AE"/>
  <circle cx="35.1" cy="29" r="2.3" fill="#00E5FF"/>
  <circle cx="41.2" cy="29" r="2.3" fill="#40C4FF"/>
  <circle cx="47.4" cy="29" r="2.3" fill="#7C4DFF"/>
  <circle cx="53.5" cy="29" r="2.3" fill="#FF4081"/>
</svg>`)),

	"Strobe": fyne.NewStaticResource("strobe.svg", []byte(`<svg xmlns="http://w3.org" viewBox="0 0 64 64">
  <rect x="10" y="16" width="44" height="22" rx="4" fill="#263238" stroke="#111111" stroke-width="2"/>
  <rect x="14" y="20" width="36" height="14" rx="2" fill="#E1F5FE"/>
  <path d="M35 18 L24 35 L32 35 L27 54 L43 32 L34 32 Z" fill="#FFD600" stroke="#111111" stroke-width="1.5"/>
  <path d="M8 10 L14 14 M56 10 L50 14 M32 6 L32 12" stroke="#FFD600" stroke-width="3" stroke-linecap="round"/>
</svg>`)),

	"Laser": fyne.NewStaticResource("laser.svg", []byte(`<svg xmlns="http://w3.org" viewBox="0 0 64 64">
  <path d="M32 22 L8 56 M32 22 L20 58 M32 22 L32 58 M32 22 L44 58 M32 22 L56 56" stroke="#00E676" stroke-width="3" stroke-linecap="round"/>
  <rect x="17" y="10" width="30" height="16" rx="3" fill="#263238" stroke="#111111" stroke-width="2"/>
  <circle cx="32" cy="18" r="3.5" fill="#00E676"/>
</svg>`)),

	"Pinspot": fyne.NewStaticResource("pinspot.svg", []byte(`<svg xmlns="http://w3.org" viewBox="0 0 64 64">
  <path d="M27 30 L21 56 L43 56 L37 30 Z" fill="#FFF176"/>
  <ellipse cx="32" cy="56" rx="11" ry="3.5" fill="#FFEE58" stroke="#111111" stroke-width="1.2"/>
  <rect x="23" y="8" width="18" height="22" rx="3" fill="#263238" stroke="#111111" stroke-width="2"/>
</svg>`)),

	"Smoke / Hazer": fyne.NewStaticResource("hazer.svg", []byte(`<svg xmlns="http://w3.org" viewBox="0 0 64 64">
  <rect x="8" y="30" width="28" height="20" rx="4" fill="#37474F" stroke="#111111" stroke-width="2"/>
  <rect x="36" y="36" width="6" height="8" rx="1" fill="#FF7043" stroke="#111111" stroke-width="1.5"/>
  <path d="M45 36 C50 32, 54 38, 58 34 M45 42 C51 40, 53 46, 59 42 M46 28 C51 24, 55 28, 58 24" fill="none" stroke="#B3E5FC" stroke-width="3.5" stroke-linecap="round"/>
</svg>`)),
}

var RGBPatternIconNames = []string{
	"Chase",
	"Flash",
	"RGB Chase",
	"Pairs",
	"Inward",
	"Color Chase",
	"Multi Color",
	"VU Meter",
}

// GetRGBPatternIcon returns the transparent-background SVG icon resource for an RGB pattern by Name or Label.
func GetRGBPatternIcon(name string) fyne.Resource {
	switch name {
	case "Chase":
		return resourceRGBPatternChaseSvg
	case "Flash":
		return resourceRGBPatternFlashSvg
	case "RGB Chase":
		return resourceRGBPatternRGBChaseSvg
	case "Pairs":
		return resourceRGBPatternPairsSvg
	case "Inward":
		return resourceRGBPatternInwardChaseSvg
	case "Color Chase":
		return resourceRGBPatternColorChaseSvg
	case "Multi Color":
		return resourceRGBPatternMultiColorChaseSvg
	case "VU Meter":
		return resourceRGBPatternVUChaseSvg
	default:
		return nil
	}
}

var resourceRGBPatternChaseSvg = &fyne.StaticResource{
	StaticName: "rgb_pattern_chase.svg",
	StaticContent: []byte(`<svg xmlns="http://w3.org" viewBox="0 0 100 100" width="100" height="100">
  <rect x="12" y="34" width="16" height="32" rx="4" fill="#94a3b8" stroke="#111827" stroke-width="4"/>
  <rect x="33" y="34" width="16" height="32" rx="4" fill="#38bdf8" stroke="#111827" stroke-width="4"/>
  <rect x="54" y="34" width="16" height="32" rx="4" fill="#facc15" stroke="#111827" stroke-width="4"/>
  <polygon points="75,30 92,50 75,70" fill="#ef4444" stroke="#111827" stroke-width="4" stroke-linejoin="round"/>
</svg>`),
}

var resourceRGBPatternFlashSvg = &fyne.StaticResource{
	StaticName: "rgb_pattern_flash.svg",
	StaticContent: []byte(`<svg xmlns="http://w3.org" viewBox="0 0 100 100" width="100" height="100">
  <polygon points="56,12 24,54 48,54 42,88 76,44 52,44" fill="#facc15" stroke="#111827" stroke-width="5" stroke-linejoin="round"/>
</svg>`),
}

var resourceRGBPatternRGBChaseSvg = &fyne.StaticResource{
	StaticName: "rgb_pattern_rgb_chase.svg",
	StaticContent: []byte(`<svg xmlns="http://w3.org" viewBox="0 0 100 100" width="100" height="100">
  <circle cx="22" cy="50" r="13" fill="#ef4444" stroke="#111827" stroke-width="4.5"/>
  <circle cx="50" cy="50" r="13" fill="#22c55e" stroke="#111827" stroke-width="4.5"/>
  <circle cx="78" cy="50" r="13" fill="#3b82f6" stroke="#111827" stroke-width="4.5"/>
  <polyline points="20,24 80,24" fill="none" stroke="#111827" stroke-width="5.5" stroke-linecap="round"/>
  <polyline points="71,16 82,24 71,32" fill="none" stroke="#111827" stroke-width="5.5" stroke-linecap="round" stroke-linejoin="round"/>
</svg>`),
}

var resourceRGBPatternPairsSvg = &fyne.StaticResource{
	StaticName: "rgb_pattern_pairs.svg",
	StaticContent: []byte(`<svg xmlns="http://w3.org" viewBox="0 0 100 100" width="100" height="100">
  <rect x="12" y="30" width="15" height="40" rx="4" fill="#ef4444" stroke="#111827" stroke-width="4"/>
  <rect x="31" y="30" width="15" height="40" rx="4" fill="#ef4444" stroke="#111827" stroke-width="4"/>
  <rect x="54" y="30" width="15" height="40" rx="4" fill="#facc15" stroke="#111827" stroke-width="4"/>
  <rect x="73" y="30" width="15" height="40" rx="4" fill="#facc15" stroke="#111827" stroke-width="4"/>
</svg>`),
}

var resourceRGBPatternInwardChaseSvg = &fyne.StaticResource{
	StaticName: "rgb_pattern_inward_chase.svg",
	StaticContent: []byte(`<svg xmlns="http://w3.org" viewBox="0 0 100 100" width="100" height="100">
  <polyline points="14,50 38,50" fill="none" stroke="#111827" stroke-width="7" stroke-linecap="round"/>
  <polyline points="28,36 41,50 28,64" fill="none" stroke="#111827" stroke-width="7" stroke-linecap="round" stroke-linejoin="round"/>
  <polyline points="86,50 62,50" fill="none" stroke="#111827" stroke-width="7" stroke-linecap="round"/>
  <polyline points="72,36 59,50 72,64" fill="none" stroke="#111827" stroke-width="7" stroke-linecap="round" stroke-linejoin="round"/>
  <circle cx="50" cy="50" r="8" fill="#ef4444" stroke="#111827" stroke-width="3.5"/>
</svg>`),
}

var resourceRGBPatternColorChaseSvg = &fyne.StaticResource{
	StaticName: "rgb_pattern_color_chase.svg",
	StaticContent: []byte(`<svg xmlns="http://w3.org" viewBox="0 0 100 100" width="100" height="100">
  <rect x="12" y="32" width="16" height="36" rx="4" fill="#ef4444" stroke="#111827" stroke-width="4"/>
  <rect x="32" y="32" width="16" height="36" rx="4" fill="#facc15" stroke="#111827" stroke-width="4"/>
  <rect x="52" y="32" width="16" height="36" rx="4" fill="#22c55e" stroke="#111827" stroke-width="4"/>
  <rect x="72" y="32" width="16" height="36" rx="4" fill="#a855f7" stroke="#111827" stroke-width="4"/>
</svg>`),
}

var resourceRGBPatternMultiColorChaseSvg = &fyne.StaticResource{
	StaticName: "rgb_pattern_multi_color_chase.svg",
	StaticContent: []byte(`<svg xmlns="http://w3.org" viewBox="0 0 100 100" width="100" height="100">
  <circle cx="30" cy="30" r="14" fill="#ef4444" stroke="#111827" stroke-width="4.5"/>
  <circle cx="70" cy="30" r="14" fill="#facc15" stroke="#111827" stroke-width="4.5"/>
  <circle cx="30" cy="70" r="14" fill="#22c55e" stroke="#111827" stroke-width="4.5"/>
  <circle cx="70" cy="70" r="14" fill="#3b82f6" stroke="#111827" stroke-width="4.5"/>
</svg>`),
}

var resourceRGBPatternVUChaseSvg = &fyne.StaticResource{
	StaticName: "rgb_pattern_vu_chase.svg",
	StaticContent: []byte(`<svg xmlns="http://w3.org" viewBox="0 0 100 100" width="100" height="100">
  <rect x="14" y="58" width="14" height="24" rx="3" fill="#22c55e" stroke="#111827" stroke-width="4"/>
  <rect x="33" y="44" width="14" height="38" rx="3" fill="#22c55e" stroke="#111827" stroke-width="4"/>
  <rect x="52" y="30" width="14" height="52" rx="3" fill="#facc15" stroke="#111827" stroke-width="4"/>
  <rect x="71" y="18" width="14" height="64" rx="3" fill="#ef4444" stroke="#111827" stroke-width="4"/>
</svg>`),
}

var ScannerPatternIconNames = []string{
	"Circle",
	"Left Right",
	"Up Down",
	"Zig Zag",
	"Sweep",
	"Figure 8",
	"Diamond",
	"Stop",
}

// GetScannerPatternIcon returns the SVG icon resource for a scanner pattern by Name or Label.
func GetScannerPatternIcon(name string) fyne.Resource {
	switch name {
	case "Circle":
		return resourcePatternCircleSvg
	case "Left Right":
		return resourcePatternLeftRightSvg
	case "Up Down":
		return resourcePatternUpDownSvg
	case "Zig Zag":
		return resourcePatternZigZagSvg
	case "Sweep":
		return resourcePatternSweepSvg
	case "Figure 8":
		return resourcePatternFigure8Svg
	case "Diamond":
		return resourcePatternDiamondSvg
	case "Stop":
		return resourcePatternStopSvg
	default:
		return nil
	}
}

var resourcePatternCircleSvg = &fyne.StaticResource{
	StaticName: "pattern_circle.svg",
	StaticContent: []byte(`<svg xmlns="http://w3.org" viewBox="0 0 100 100" width="100" height="100">
  <circle cx="50" cy="50" r="32" fill="none" stroke="#111827" stroke-width="8" stroke-dasharray="150 28" stroke-linecap="round"/>
  <polygon points="82,40 92,56 72,56" fill="#0284c7" stroke="#111827" stroke-width="2.5" stroke-linejoin="round"/>
</svg>`),
}

var resourcePatternLeftRightSvg = &fyne.StaticResource{
	StaticName: "pattern_leftright.svg",
	StaticContent: []byte(`<svg xmlns="http://w3.org" viewBox="0 0 100 100" width="100" height="100">
  <line x1="26" y1="50" x2="74" y2="50" stroke="#111827" stroke-width="8.5" stroke-linecap="round"/>
  <polyline points="36,32 16,50 36,68" fill="none" stroke="#111827" stroke-width="8.5" stroke-linecap="round" stroke-linejoin="round"/>
  <polyline points="64,32 84,50 64,68" fill="none" stroke="#111827" stroke-width="8.5" stroke-linecap="round" stroke-linejoin="round"/>
</svg>`),
}

var resourcePatternUpDownSvg = &fyne.StaticResource{
	StaticName: "pattern_updown.svg",
	StaticContent: []byte(`<svg xmlns="http://w3.org" viewBox="0 0 100 100" width="100" height="100">
  <line x1="50" y1="26" x2="50" y2="74" stroke="#111827" stroke-width="8.5" stroke-linecap="round"/>
  <polyline points="32,36 50,16 68,36" fill="none" stroke="#111827" stroke-width="8.5" stroke-linecap="round" stroke-linejoin="round"/>
  <polyline points="32,64 50,84 68,64" fill="none" stroke="#111827" stroke-width="8.5" stroke-linecap="round" stroke-linejoin="round"/>
</svg>`),
}

var resourcePatternZigZagSvg = &fyne.StaticResource{
	StaticName: "pattern_zigzag.svg",
	StaticContent: []byte(`<svg xmlns="http://w3.org" viewBox="0 0 100 100" width="100" height="100">
  <polyline points="14,68 32,32 50,68 68,32 86,68" fill="none" stroke="#111827" stroke-width="8.5" stroke-linecap="round" stroke-linejoin="round"/>
  <circle cx="14" cy="68" r="6" fill="#0284c7" stroke="#111827" stroke-width="2.5"/>
  <circle cx="86" cy="68" r="6" fill="#0284c7" stroke="#111827" stroke-width="2.5"/>
</svg>`),
}

var resourcePatternSweepSvg = &fyne.StaticResource{
	StaticName: "pattern_sweep.svg",
	StaticContent: []byte(`<svg xmlns="http://w3.org" viewBox="0 0 100 100" width="100" height="100">
  <path d="M18,40 Q50,78 82,40" fill="none" stroke="#111827" stroke-width="8.5" stroke-linecap="round"/>
  <polyline points="26,29 14,42 30,48" fill="none" stroke="#111827" stroke-width="7.5" stroke-linecap="round" stroke-linejoin="round"/>
  <polyline points="74,29 86,42 70,48" fill="none" stroke="#111827" stroke-width="7.5" stroke-linecap="round" stroke-linejoin="round"/>
</svg>`),
}

var resourcePatternFigure8Svg = &fyne.StaticResource{
	StaticName: "pattern_figure8.svg",
	StaticContent: []byte(`<svg xmlns="http://w3.org" viewBox="0 0 100 100" width="100" height="100">
  <path d="M50,50 C34,26 14,28 14,50 C14,72 34,74 50,50 C66,26 86,28 86,50 C86,72 66,74 50,50 Z" fill="none" stroke="#111827" stroke-width="8" stroke-linecap="round" stroke-linejoin="round"/>
  <circle cx="50" cy="50" r="6" fill="#0284c7" stroke="#111827" stroke-width="2.5"/>
</svg>`),
}

var resourcePatternDiamondSvg = &fyne.StaticResource{
	StaticName: "pattern_diamond.svg",
	StaticContent: []byte(`<svg xmlns="http://w3.org" viewBox="0 0 100 100" width="100" height="100">
  <polygon points="50,16 84,50 50,84 16,50" fill="none" stroke="#111827" stroke-width="8" stroke-linejoin="round"/>
  <circle cx="50" cy="16" r="6" fill="#0284c7" stroke="#111827" stroke-width="2.5"/>
  <circle cx="84" cy="50" r="6" fill="#0284c7" stroke="#111827" stroke-width="2.5"/>
  <circle cx="50" cy="84" r="6" fill="#0284c7" stroke="#111827" stroke-width="2.5"/>
  <circle cx="16" cy="50" r="6" fill="#0284c7" stroke="#111827" stroke-width="2.5"/>
</svg>`),
}

var resourcePatternStopSvg = &fyne.StaticResource{
	StaticName: "pattern_stop.svg",
	StaticContent: []byte(`<svg xmlns="http://w3.org" viewBox="0 0 100 100" width="100" height="100">
  <rect x="26" y="26" width="48" height="48" rx="9" fill="#ef4444" stroke="#111827" stroke-width="5"/>
</svg>`),
}

func GetFixtureIcon(name string) fyne.Resource {

	if name == "" || name == "None" {
		return nil
	}

	if res, ok := iconResources[name]; ok {
		return res
	}

	if res := GetScannerPatternIcon(name); res != nil {
		return res
	}

	if res := GetRGBPatternIcon(name); res != nil {
		return res
	}

	if res := GetGoboIcon(name); res != nil {
		return res
	}

	return functionIconResources[name]
}
