//go:build ignore

package main

import (
	"fmt"
	"os"
	"strings"
)

type settingDef struct {
	Name  string
	Value string
	Gobo  string
}

type channelDef struct {
	Name       string
	MaxDegrees int
	Value      *int
	Settings   []settingDef
}

type fixtureDef struct {
	ID       int
	Name     string
	Label    string
	Type     string
	Group    int
	Number   int
	Universe int
	Address  int
	Channels []channelDef
}

func iv(v int) *int { return &v }
func cMax(name string) channelDef {
	return channelDef{Name: name, MaxDegrees: 255}
}
func cStat(name string, val int) channelDef {
	return channelDef{Name: name, Value: iv(val)}
}
func cSet(name string, sets []settingDef) channelDef {
	return channelDef{Name: name, Settings: sets}
}

func standardShutter(openVal, strobeVal string) channelDef {
	return cSet("Shutter", []settingDef{
		{Name: "Open", Value: openVal},
		{Name: "Strobe", Value: strobeVal},
	})
}

func standardStrobe() channelDef {
	return cSet("Strobe", []settingDef{
		{Name: "Open", Value: "0"},
		{Name: "Slow", Value: "60"},
		{Name: "Medium", Value: "150"},
		{Name: "Fast", Value: "235"},
	})
}

func standardRotate() channelDef {
	return cSet("Rotate", []settingDef{
		{Name: "Stop", Value: "0"},
		{Name: "Clockwise", Value: "65"},
		{Name: "Counter-Clockwise", Value: "190"},
	})
}

func standardSpeed() channelDef {
	return cSet("ProgramSpeed", []settingDef{
		{Name: "Slow", Value: "40"},
		{Name: "Medium", Value: "128"},
		{Name: "Fast", Value: "220"},
	})
}

func goboWheel(vals []string, patterns []string) channelDef {
	sets := []settingDef{{Name: "Open", Value: "0", Gobo: "Open"}}
	for i, p := range patterns {
		name := fmt.Sprintf("Gobo %d (%s)", i+1, p)
		goboKey := p
		if strings.HasPrefix(p, "Large Reducer") || strings.HasPrefix(p, "Medium Reducer") ||
			strings.HasPrefix(p, "Small Reducer") || strings.HasPrefix(p, "Micro Pinpoint") ||
			strings.HasPrefix(p, "Dot Ring") || strings.HasPrefix(p, "Concentric Rings") ||
			strings.HasPrefix(p, "4-Dot Square") || strings.HasPrefix(p, "Triangle Dots") ||
			strings.HasPrefix(p, "Starburst") || strings.HasPrefix(p, "Slash Bars") ||
			strings.HasPrefix(p, "Turbine Blades") || strings.HasPrefix(p, "Multi-Dot Cluster") {
			goboKey = sharpyKeyFor(p)
		}
		sets = append(sets, settingDef{Name: name, Value: vals[i], Gobo: goboKey})
	}
	return cSet("Gobo", sets)
}

func sharpyKeyFor(pattern string) string {
	switch pattern {
	case "Large Reducer":
		return "Gobo 1 (Large Reducer)"
	case "Medium Reducer":
		return "Gobo 2 (Medium Reducer)"
	case "Small Reducer":
		return "Gobo 3 (Small Reducer)"
	case "Micro Pinpoint":
		return "Gobo 4 (Micro Pinpoint)"
	case "Dot Ring":
		return "Gobo 5 (Dot Ring)"
	case "Concentric Rings":
		return "Gobo 6 (Concentric Rings)"
	case "4-Dot Square":
		return "Gobo 7 (4-Dot Square)"
	case "Triangle Dots":
		return "Gobo 8 (Triangle Dots)"
	case "Starburst":
		return "Gobo 9 (Starburst)"
	case "Slash Bars":
		return "Gobo 10 (Slash Bars)"
	case "Turbine Blades":
		return "Gobo 11 (Turbine Blades)"
	case "Multi-Dot Cluster":
		return "Gobo 12 (Multi-Dot Cluster)"
	default:
		return pattern
	}
}

func colorWheel(entries ...string) channelDef {
	var sets []settingDef
	for i := 0; i < len(entries); i += 2 {
		sets = append(sets, settingDef{Name: entries[i], Value: entries[i+1]})
	}
	return cSet("Color", sets)
}

func progWheel(entries ...string) channelDef {
	var sets []settingDef
	for i := 0; i < len(entries); i += 2 {
		sets = append(sets, settingDef{Name: entries[i], Value: entries[i+1]})
	}
	return cSet("Program", sets)
}

func rgbCh() []channelDef { return []channelDef{cMax("Red1"), cMax("Green1"), cMax("Blue1")} }
func rgbwCh() []channelDef {
	return []channelDef{cMax("Red1"), cMax("Green1"), cMax("Blue1"), cMax("White1")}
}
func rgbauv() []channelDef {
	return []channelDef{cMax("Red1"), cMax("Green1"), cMax("Blue1"), cStat("Static Amber", 0), cMax("White1"), cStat("Static UV", 0)}
}
func rgbwauv() []channelDef {
	return []channelDef{cMax("Red1"), cMax("Green1"), cMax("Blue1"), cMax("White1"), cStat("Static Amber", 0), cStat("Static UV", 0)}
}

func buildFixtures() []fixtureDef {
	clubGobos := []string{"Star Circle", "Triangle Holes", "Broken Ring", "Sunburst", "Fan Blades", "Spiral", "Web Maze"}
	pocketGobos := []string{"Star Circle", "Cross Bars", "Broken Ring", "Sunburst", "Triangle Holes", "Spiral", "Tunnel"}
	mazeGobos := []string{"Web Maze", "Star Circle", "Sunburst", "Broken Ring", "Fan Blades", "Spiral", "Shatter Shards"}
	proGobos := []string{"Turbine Blades", "Concentric Rings", "Dot Ring", "Slash Bars", "Shatter Shards", "Wave Ribbons", "Multi-Dot Cluster"}

	return []fixtureDef{
		{1, "Chauvet SlimPAR 56", "SlimPAR 56", "rgb", 1, 1, 1, 1, rgbCh()},
		{2, "Chauvet SlimPAR 64", "SlimPAR 64", "rgb", 1, 2, 1, 4, rgbCh()},
		{3, "ADJ Mega Par Profile Plus", "Mega Par Plus", "rgb", 1, 3, 1, 7, []channelDef{cMax("Red1"), cMax("Green1"), cMax("Blue1"), cStat("Static UV", 0), cMax("Master")}},
		{4, "Chauvet Intimidator Spot 110", "Spot 110", "scanner", 3, 1, 1, 20, []channelDef{
			cMax("Pan"), cMax("Tilt"),
			colorWheel("White", "0", "Red", "48", "Green", "80", "Blue", "112", "Yellow", "144", "Magenta", "176", "Amber", "208", "Cyan", "240"),
			standardShutter("8", "75"), cMax("Master"),
			goboWheel([]string{"48", "80", "112", "144", "176", "208", "240"}, []string{"Star Circle", "Triangle Holes", "Broken Ring", "Fan Blades", "Tunnel", "Spiral", "Sunburst"}),
		}},
		{5, "Chauvet Intimidator Spot 160", "Spot 160", "scanner", 3, 2, 1, 26, []channelDef{
			cMax("Pan"), cStat("Static Pan Fine", 0), cMax("Tilt"), cStat("Static Tilt Fine", 0), cStat("Static Pan/Tilt Speed", 0),
			colorWheel("White", "0", "Orange", "10", "Lime Green", "17", "Cyan", "24", "Red", "31", "Green", "38", "Magenta", "45", "Yellow", "52", "Dark Blue", "59"),
			goboWheel([]string{"10", "17", "24", "31", "38", "45", "52"}, []string{"Tunnel", "Fan Blades", "Star Circle", "Broken Ring", "Shatter Shards", "Wave Ribbons", "Spiral"}),
			standardShutter("5", "45"), cMax("Master"), cStat("Static Function", 0), cStat("Static Movement Macro", 0),
		}},
		{6, "Chauvet Intimidator Spot 255 IRC", "Spot 255", "scanner", 3, 3, 1, 37, []channelDef{
			cMax("Pan"), cStat("Static Pan Fine", 0), cMax("Tilt"), cStat("Static Tilt Fine", 0), cStat("Static Speed", 0),
			colorWheel("White", "0", "Yellow", "10", "Pink", "17", "Green", "24", "Red", "31", "Light Blue", "38", "Kelly Green", "45", "Orange", "52", "Dark Blue", "60"),
			goboWheel([]string{"10", "18", "26", "34", "42", "50", "58"}, mazeGobos),
			cStat("Static Gobo Rotation", 0), cStat("Static Prism", 0), standardShutter("5", "45"), cMax("Master"), cStat("Static Function", 0), cStat("Static Movement Macro", 0),
		}},
		{7, "ADJ Inno Pocket Spot", "Inno Pocket", "scanner", 3, 4, 1, 50, []channelDef{
			cMax("Pan"), cStat("Static Pan Fine", 0), cMax("Tilt"), cStat("Static Tilt Fine", 0),
			colorWheel("White", "0", "Red", "11", "Orange", "18", "Yellow", "25", "Green", "32", "Blue", "39", "Light Blue", "46", "Pink", "53"),
			goboWheel([]string{"11", "19", "27", "35", "43", "51", "59"}, pocketGobos),
			standardShutter("12", "75"), cMax("Master"), cStat("Static Movement Speed", 0), cStat("Static Function", 0), cStat("Static Dimmer Curve", 0),
		}},
		{8, "ADJ Pocket Pro", "Pocket Pro", "scanner", 3, 5, 1, 61, []channelDef{
			cMax("Pan"), cMax("Tilt"),
			colorWheel("White", "0", "Red", "11", "Orange", "18", "Yellow", "25", "Green", "32", "Blue", "39", "Light Blue", "46", "Pink", "53"),
			goboWheel([]string{"11", "19", "27", "35", "43", "51", "59"}, pocketGobos),
			standardShutter("12", "75"), cMax("Master"), cStat("Static Position Effect", 0), cStat("Static Position Effect Rate", 0), cStat("Static Dimmer Mode", 0), cStat("Static Pan/Tilt Speed", 0), cStat("Static Function", 0),
		}},
		{9, "Chauvet Swarm 5 FX", "Swarm 5 FX", "projector", 5, 1, 1, 100, []channelDef{
			progWheel("Blackout", "0", "Derby Only", "15", "Laser Only", "35", "Strobe Only", "55", "Derby + Strobe", "75", "Derby + Laser", "95", "Laser + Strobe", "115", "All Effects", "135", "Auto Show", "175", "Sound Active", "225"),
			colorWheel("Blackout", "0", "Red", "15", "Green", "30", "Blue", "45", "Amber", "60", "White", "75", "RGBWA All", "180", "Auto Color", "225"),
			standardSpeed(), standardStrobe(), standardRotate(),
			cStat("Static Laser", 0), cStat("Static Laser Strobe", 0), cStat("Static Laser Motor", 0), cStat("Static Strobe White", 0),
		}},
		{10, "ADJ Stinger II", "Stinger II", "projector", 5, 2, 1, 109, []channelDef{
			progWheel("Blackout", "0", "Show 1", "30", "Show 2", "65", "Show 3", "100", "Show 4", "135", "Show 5", "170", "Auto Show", "210", "Sound Active", "245"),
			colorWheel("Blackout", "0", "Red", "20", "Green", "40", "Blue", "60", "White", "80", "Amber", "100", "Pink", "120", "All Colors", "220"),
			standardStrobe(), cStat("Static UV", 0), standardSpeed(), cStat("Static Laser", 0), cStat("Static Laser Strobe", 0), standardRotate(), cStat("Static Laser Rotation", 0),
		}},
		{11, "Chauvet COLORband PiX", "COLORband PiX", "rgb", 1, 4, 1, 12, rgbCh()},
		{12, "Chauvet COLORband PiX-M", "COLORband PiX-M", "rgb", 1, 5, 1, 15, []channelDef{cStat("Static Tilt", 128), cStat("Static Tilt Speed", 0), cMax("Red1"), cMax("Green1"), cMax("Blue1")}},
		{13, "Chauvet Freedom Par Hex-4", "Freedom Hex-4", "rgb", 1, 6, 1, 20, rgbauv()},
		{14, "Chauvet SlimPAR Pro H USB", "SlimPAR Pro H", "rgb", 1, 7, 1, 26, rgbauv()},
		{15, "ADJ Mega Hex Par", "Mega Hex Par", "rgb", 1, 8, 1, 32, rgbwauv()},
		{16, "Chauvet Intimidator Wash Zoom 350 IRC", "Wash Zoom 350", "scanner", 3, 6, 1, 72, []channelDef{
			cMax("Pan"), cMax("Tilt"), cStat("Static Pan/Tilt Speed", 0), cMax("Red1"), cMax("Green1"), cMax("Blue1"), cMax("White1"), cStat("Static Color Macro", 0),
			standardShutter("5", "50"), cMax("Master"), cStat("Static Function", 0), cStat("Static Movement Macro", 0), cStat("Static Zoom", 128), cStat("Static Dimmer Speed", 0),
		}},
		{17, "ADJ Focus Spot 2X", "Focus Spot 2X", "scanner", 3, 7, 1, 86, []channelDef{
			cMax("Pan"), cStat("Static Pan Fine", 0), cMax("Tilt"), cStat("Static Tilt Fine", 0),
			colorWheel("White", "0", "Red", "10", "Orange", "17", "Yellow", "24", "Green", "31", "Blue", "38", "Light Blue", "45", "Pink", "52"),
			goboWheel([]string{"10", "18", "26", "34", "42", "50"}, pocketGobos[:6]),
			cStat("Static Gobo Rotation", 0), cStat("Static Prism", 0), cStat("Static Prism Rotation", 0), standardShutter("12", "75"), cMax("Master"),
			cStat("Static Focus", 128), cStat("Static UV", 0), cStat("Static Show", 0), cStat("Static Show Speed", 0), cStat("Static Pan/Tilt Speed", 0),
		}},
		{18, "Chauvet GigBAR Move", "GigBAR Move", "projector", 5, 3, 1, 118, []channelDef{
			progWheel("Blackout", "0", "Auto Show 1", "25", "Auto Show 2", "55", "Auto Show 3", "85", "Auto Show 4", "115", "Auto All", "145", "Sound Show 1", "175", "Sound All", "235"),
			standardSpeed(), cStat("Static Auto Sound Sensitivity", 0),
			cStat("Static Par1 Red", 0), cStat("Static Par1 Green", 0), cStat("Static Par1 Blue", 0), cStat("Static Par1 UV", 0),
			cStat("Static Par2 Red", 0), cStat("Static Par2 Green", 0), cStat("Static Par2 Blue", 0), cStat("Static Par2 UV", 0),
			cStat("Static Derby1 Color", 0), standardRotate(), cStat("Static Derby2 Color", 0), standardStrobe(), cStat("Static Laser", 0), cStat("Static Moving Head Macro", 0),
		}},
		{19, "ADJ Revo 4 IR", "Revo 4 IR", "projector", 5, 4, 1, 135, []channelDef{
			progWheel("Blackout", "0", "Pattern 1", "25", "Pattern 2", "55", "Pattern 3", "85", "Pattern 4", "115", "Pattern 5", "145", "Pattern 6", "175", "Auto Show", "215", "Sound Active", "245"),
			colorWheel("Red", "20", "Green", "55", "Blue", "90", "White", "125", "RGBW Mix", "210"),
			standardSpeed(), cMax("Master"),
		}},
		{20, "Chauvet Scorpion Storm FX RGB", "Scorpion FX", "projector", 5, 5, 1, 139, []channelDef{
			progWheel("Blackout", "0", "Auto Fast", "45", "Auto Slow", "95", "Sound Fast", "145", "Sound Slow", "195", "Random", "240"),
			colorWheel("Red", "25", "Green", "65", "Blue", "105", "Red + Green", "145", "Green + Blue", "185", "RGB All", "235"),
			standardStrobe(), standardRotate(), cStat("Static Motor 2", 0), cStat("Static Laser Speed", 128),
		}},
		{21, "Chauvet Intimidator Beam 140SR", "Beam 140SR", "scanner", 3, 8, 1, 140, []channelDef{
			cMax("Pan"), cStat("Static Pan Fine", 0), cMax("Tilt"), cStat("Static Tilt Fine", 0), cStat("Static Pan/Tilt Speed", 0),
			colorWheel("White", "0", "Red", "4", "Yellow", "8", "Sky Blue", "12", "Green", "16", "Lime Green", "20", "Magenta", "36", "Cyan", "40"),
			goboWheel([]string{"4", "8", "12", "16", "20", "24"}, []string{"Large Reducer", "Medium Reducer", "Small Reducer", "Dot Ring", "4-Dot Square", "Turbine Blades"}),
			cStat("Static Prism", 0), cStat("Static Prism Rotation", 0), cStat("Static Focus", 128), standardShutter("4", "50"), cMax("Master"), cStat("Static Function", 0), cStat("Static Movement Macro", 0),
		}},
		{22, "ADJ Vizi Beam RXONE", "Vizi RXONE", "scanner", 3, 9, 1, 154, []channelDef{
			cMax("Pan"), cMax("Tilt"),
			colorWheel("White", "0", "Red", "6", "Blue", "10", "Green", "14", "Light Yellow", "19", "Orange", "23", "Magenta", "27", "Yellow", "35"),
			goboWheel([]string{"6", "11", "16", "21", "26", "31"}, []string{"Large Reducer", "Small Reducer", "Micro Pinpoint", "Triangle Dots", "Slash Bars", "Multi-Dot Cluster"}),
			standardShutter("32", "80"), cMax("Master"), cStat("Static Prism", 0), cStat("Static Prism Rotation", 0), cStat("Static Frost", 0),
			cStat("Static Pan/Tilt Macro", 0), cStat("Static Pan/Tilt Macro Speed", 0), cStat("Static Color Time", 0), cStat("Static Gobo Time", 0), cStat("Static Pan/Tilt Speed", 0), cStat("Static Function", 0),
		}},
		{23, "Chauvet COLORdash Par H12IP", "COLORdash H12IP", "rgb", 1, 9, 1, 169, rgbauv()},
		{24, "ADJ Saber Spot RGBW", "Saber Spot", "rgb", 1, 10, 1, 175, rgbwCh()},
		{25, "Chauvet Pinspot Q1Z ILS", "Pinspot Q1Z", "rgb", 1, 11, 1, 179, rgbwCh()},
		{26, "Chauvet Circus 2.0 IRC", "Circus 2.0", "projector", 5, 6, 1, 183, []channelDef{
			progWheel("Blackout", "0", "Pattern 1", "30", "Pattern 2", "75", "Pattern 3", "120", "Auto Show", "180", "Sound Active", "235"),
			standardStrobe(), standardRotate(), standardSpeed(),
		}},
		{27, "Chauvet Derby X", "Derby X", "projector", 5, 7, 1, 186, []channelDef{
			colorWheel("Blackout", "0", "Red", "30", "Green", "65", "Blue", "100", "Red + Green", "135", "Green + Blue", "170", "RGB All", "220"),
			standardStrobe(), standardRotate(), progWheel("Manual", "0", "Auto Show", "100", "Sound Active", "210"), standardSpeed(), cStat("Static Dimmer", 255),
		}},
		{28, "ADJ Flat Par TW12", "Flat Par TW12", "rgb", 1, 8, 1, 190, []channelDef{cMax("White1"), cStat("Static Warm White", 0), cStat("Static Amber", 0)}},
		{29, "ADJ Starburst", "Starburst", "projector", 5, 9, 1, 193, []channelDef{
			cMax("Red1"), cMax("Green1"), cMax("Blue1"), cMax("White1"), cStat("Static Yellow", 0), cStat("Static Purple", 0),
			standardStrobe(), cMax("Master"), standardRotate(),
			progWheel("Manual", "0", "Color Fade", "60", "Color Change", "120", "Auto Show", "180", "Sound Active", "235"),
			standardSpeed(), cStat("Static Dimmer Curve", 0),
		}},
		{30, "Chauvet Geyser P7", "Geyser P7", "projector", 5, 10, 1, 205, []channelDef{
			cMax("Master"), cMax("Red1"), cMax("Green1"), cMax("Blue1"), cStat("Static Amber", 0), cStat("Static UV", 0),
			progWheel("Off", "0", "Auto Color 1", "45", "Auto Color 2", "105", "Auto Color 3", "165", "Sound Active", "225"),
			standardSpeed(), standardStrobe(), cStat("Static Color Mixing", 0), cStat("Static Color Macro", 0), cStat("Static Color Macro Speed", 0),
			cStat("Static Fog Timer Interval", 0), cStat("Static Fog Timer Duration", 0), cStat("Static Wireless Control", 0),
		}},
		{31, "Cameo Flat PAR RGBW 10 IR", "Cameo Flat RGBW", "rgb", 1, 12, 1, 220, rgbwCh()},
		{32, "Cameo Thunder Wash 600 RGBW", "Thunder Wash 600", "rgb", 1, 13, 1, 224, []channelDef{
			cMax("Master"), cMax("Strobe"), cStat("Static Strobe Duration", 0), cMax("Red1"), cMax("Green1"), cMax("Blue1"), cMax("White1"),
		}},
		{33, "Cameo HydraBeam 400 RGBW", "HydraBeam 400", "scanner", 3, 10, 1, 231, []channelDef{
			cMax("Master"), standardShutter("0", "80"), cMax("Red1"), cMax("Green1"), cMax("Blue1"), cMax("White1"), cMax("Pan"), cMax("Tilt"),
			cStat("Static Head 1 Dimmer", 255), cStat("Static Head 2 Pan", 128), cStat("Static Head 2 Tilt", 128), cStat("Static Head 2 Dimmer", 255),
			cStat("Static Head 3 Pan", 128), cStat("Static Head 3 Tilt", 128), cStat("Static Head 3 Dimmer", 255),
			cStat("Static Head 4 Pan", 128), cStat("Static Head 4 Tilt", 128), cStat("Static Head 4 Dimmer", 255), cStat("Static Head Speed", 0),
		}},
		{34, "Eurolite LED TMH-X4", "TMH-X4 Wash", "scanner", 3, 11, 1, 250, []channelDef{
			cMax("Pan"), cStat("Static Pan Fine", 0), cMax("Tilt"), cStat("Static Tilt Fine", 0), cStat("Static Pan/Tilt Speed", 0),
			cMax("Master"), standardShutter("10", "75"), cMax("Red1"), cMax("Green1"), cMax("Blue1"), cMax("White1"),
			cStat("Static Color Preset", 0), cStat("Static Color Temperature", 0), cStat("Static Zoom", 128), cStat("Static Auto Show", 0), cStat("Static Function", 0),
		}},
		{35, "Eurolite LED KLS Laser Bar Next FX", "KLS Next FX", "projector", 5, 11, 1, 266, []channelDef{
			progWheel("Blackout", "0", "Auto Show 1", "25", "Auto Show 2", "55", "Auto Show 3", "85", "Auto Show 4", "115", "Auto All", "155", "Sound Show 1", "195", "Sound All", "235"),
			standardSpeed(), cMax("Master"), standardStrobe(), cStat("Static Spot 1-2 Color", 0), cStat("Static Derby 1-2 Color", 0), standardRotate(),
			cStat("Static Strobe LED", 0), cStat("Static Laser Red/Green", 0), cStat("Static Laser Rotation", 0), cStat("Static Sound Sensitivity", 0),
		}},
		{36, "Stairville MH-X50+ LED Spot", "MH-X50+ Spot", "scanner", 3, 12, 1, 277, []channelDef{
			cMax("Pan"), cMax("Tilt"), cStat("Static Pan Fine", 0), cStat("Static Tilt Fine", 0), cStat("Static Pan/Tilt Speed", 0),
			colorWheel("White", "0", "Yellow", "12", "Pink", "24", "Green", "36", "Red", "48", "Light Blue", "60", "Orange", "72", "Dark Blue", "84"),
			standardShutter("5", "50"), cMax("Master"), goboWheel([]string{"12", "24", "36", "48", "60", "72", "84"}, clubGobos),
			cStat("Static Gobo Rotation", 0), cStat("Static Prism", 0), cStat("Static Focus", 128), cStat("Static Special Function", 0), cStat("Static Built-In Program", 0),
		}},
		{37, "Stairville Tri Flat PAR Profile 5x3W", "Tri Flat PAR", "rgb", 1, 14, 1, 291, rgbCh()},
		{38, "Stairville DJ Lase 150-RGY MKII", "DJ Lase 150", "projector", 5, 12, 1, 294, []channelDef{
			progWheel("Blackout", "0", "Auto Mode", "75", "Sound Mode", "150", "Manual Pattern", "220"),
			colorWheel("Red", "30", "Green", "95", "Yellow (R+G)", "160", "Auto Color", "225"),
			standardStrobe(), standardRotate(), standardSpeed(), cStat("Static Pattern Selection", 0), cStat("Static Horizontal Position", 128), cStat("Static Vertical Position", 128),
		}},
		{39, "Equinox Fusion 100 Spot MKIII", "Fusion 100", "scanner", 3, 13, 1, 295, []channelDef{
			cMax("Pan"), cStat("Static Pan Fine", 0), cMax("Tilt"), cStat("Static Tilt Fine", 0), cStat("Static Pan/Tilt Speed", 0), cMax("Master"), standardShutter("12", "75"),
			colorWheel("White", "0", "Red", "10", "Orange", "18", "Yellow", "26", "Green", "34", "Blue", "42", "Cyan", "50", "Magenta", "58"),
			goboWheel([]string{"10", "18", "26", "34", "42", "50", "58"}, pocketGobos), cStat("Static Function", 0),
		}},
		{40, "Equinox Microbar Multi System", "Microbar", "projector", 5, 13, 1, 305, []channelDef{
			progWheel("Blackout", "0", "Show 1", "35", "Show 2", "75", "Show 3", "115", "Auto Show", "175", "Sound Active", "230"),
			standardSpeed(), standardStrobe(), standardRotate(), cStat("Static Laser", 0), cStat("Static Sound Sensitivity", 0),
		}},
		{41, "Martin RUSH PAR 2 RGBW Zoom", "RUSH PAR 2", "rgb", 1, 15, 1, 311, []channelDef{cMax("Red1"), cMax("Green1"), cMax("Blue1"), cMax("White1"), cStat("Static Zoom", 128)}},
		{42, "Martin THRILL Mini Profile", "THRILL Mini", "scanner", 3, 14, 1, 316, []channelDef{
			standardShutter("20", "80"), cMax("Master"),
			colorWheel("White", "0", "Red", "12", "Orange", "24", "Yellow", "36", "Green", "48", "Cyan", "60", "Blue", "72", "Magenta", "84"),
			goboWheel([]string{"12", "24", "36", "48", "60", "72", "84", "96"}, append(clubGobos, "Shatter Shards")),
			cMax("Pan"), cStat("Static Pan Fine", 0), cMax("Tilt"), cStat("Static Tilt Fine", 0), cStat("Static Pan/Tilt Speed", 0), cStat("Static Control", 0),
		}},
		{43, "Martin RUSH MH 1 Profile", "RUSH MH 1", "scanner", 3, 15, 1, 326, []channelDef{
			standardShutter("20", "80"), cMax("Master"),
			colorWheel("White", "0", "Yellow", "12", "Blue", "24", "Pink", "36", "Green", "48", "Orange", "60", "Red", "72"),
			cStat("Static Color Wheel 2", 0), goboWheel([]string{"12", "24", "36", "48", "60", "72", "84"}, proGobos),
			cStat("Static Rotating Gobo Index", 0), cStat("Static Fixed Gobo Wheel", 0), cStat("Static Prism", 0), cStat("Static Prism Index", 0), cStat("Static Iris", 0), cStat("Static Focus", 128),
			cMax("Pan"), cStat("Static Pan Fine", 0), cMax("Tilt"), cStat("Static Tilt Fine", 0), cStat("Static Pan/Tilt Speed", 0), cStat("Static Control", 0),
		}},
		{44, "Robe Robin LEDBeam 150", "LEDBeam 150", "scanner", 3, 16, 1, 343, []channelDef{
			cMax("Pan"), cStat("Static Pan Fine", 0), cMax("Tilt"), cStat("Static Tilt Fine", 0), cStat("Static Pan/Tilt Speed", 0), cStat("Static Power/Special", 0), cStat("Static Virtual Color Wheel", 0),
			cMax("Red1"), cMax("Green1"), cMax("Blue1"), cMax("White1"), cStat("Static CTC", 0), cStat("Static Color Mix Control", 45), cStat("Static Zoom", 128), standardShutter("32", "75"), cMax("Master"),
		}},
		{45, "Ape Labs ApeCoin V2", "ApeCoin V2", "rgb", 1, 16, 1, 359, rgbwCh()},
		{46, "Ape Labs Maxi V2", "Ape Labs Maxi", "rgb", 1, 17, 1, 363, rgbwCh()},
		{47, "BeamZ BBP94 Battery Uplight", "BeamZ BBP94", "rgb", 1, 18, 1, 367, rgbwauv()},
		{48, "BeamZ Panther 25 LED Spot", "Panther 25", "scanner", 3, 17, 1, 373, []channelDef{
			cMax("Pan"), cStat("Static Pan Fine", 0), cMax("Tilt"), cStat("Static Tilt Fine", 0),
			colorWheel("White", "0", "Red", "11", "Orange", "18", "Yellow", "25", "Green", "32", "Blue", "39", "Light Blue", "46", "Pink", "53"),
			goboWheel([]string{"11", "19", "27", "35", "43", "51", "59"}, pocketGobos),
			standardShutter("12", "75"), cMax("Master"), cStat("Static Pan/Tilt Speed", 0), cStat("Static Auto Program", 0), cStat("Static Sound Mode", 0),
		}},
		{49, "BeamZ Rage 1000LED", "Rage 1000LED", "projector", 5, 14, 1, 384, []channelDef{
			cMax("Master"), cMax("Red1"), cMax("Green1"), cMax("Blue1"), standardStrobe(),
			progWheel("Manual RGB", "0", "Color Fade", "75", "Color Jump", "150", "Sound Active", "225"),
		}},
		{50, "BeamZ Cobra 100 Spot", "Cobra 100 Spot", "scanner", 3, 18, 1, 390, []channelDef{
			cMax("Pan"), cStat("Static Pan Fine", 0), cMax("Tilt"), cStat("Static Tilt Fine", 0), cStat("Static Pan/Tilt Speed", 0), cMax("Master"), standardShutter("12", "75"),
			colorWheel("White", "0", "Red", "12", "Orange", "24", "Yellow", "36", "Green", "48", "Blue", "60", "Light Blue", "72", "Pink", "84"),
			goboWheel([]string{"12", "24", "36", "48", "60", "72"}, clubGobos[:6]), cStat("Static Prism", 0), cStat("Static Special Function", 0),
		}},
		{51, "Astera Titan Tube FP1", "Titan Tube", "rgb", 1, 19, 1, 401, []channelDef{cMax("Red1"), cMax("Green1"), cMax("Blue1"), cStat("Static Mint", 0), cStat("Static Amber", 0)}},
		{52, "Astera AX3 LightDrop", "Astera AX3", "rgb", 1, 20, 1, 406, rgbwCh()},
		{53, "Astera AX5 TriplePAR", "Astera AX5", "rgb", 1, 21, 1, 410, []channelDef{cMax("Red1"), cMax("Green1"), cMax("Blue1"), cStat("Static Amber", 0), cMax("White1")}},
		{54, "Claypaky Sharpy", "Sharpy", "scanner", 3, 19, 1, 415, []channelDef{
			colorWheel("White", "0", "Red", "9", "Orange", "18", "Aquamarine", "27", "Green", "36", "Light Green", "45", "Lavender", "54", "Pink", "63", "Yellow", "72", "Magenta", "81", "Cyan", "90", "Blue", "117"),
			standardShutter("255", "50"), cMax("Master"),
			goboWheel([]string{"6", "12", "18", "24", "42", "48", "54", "60", "66", "78", "90", "102"}, []string{
				"Large Reducer", "Medium Reducer", "Small Reducer", "Micro Pinpoint", "Dot Ring", "Concentric Rings", "4-Dot Square", "Triangle Dots", "Starburst", "Slash Bars", "Turbine Blades", "Multi-Dot Cluster",
			}),
			cStat("Static Prism", 0), cStat("Static Prism Rotation", 0), cStat("Static Effects", 0), cStat("Static Frost", 0), cStat("Static Focus", 128),
			cMax("Pan"), cStat("Static Pan Fine", 0), cMax("Tilt"), cStat("Static Tilt Fine", 0), cStat("Static Function", 0), cStat("Static Reset", 0), cStat("Static Lamp Control", 200),
		}},
		{55, "Claypaky Mini-B", "Mini-B", "scanner", 3, 20, 1, 431, []channelDef{
			cMax("Pan"), cStat("Static Pan Fine", 0), cMax("Tilt"), cStat("Static Tilt Fine", 0), cStat("Static Pan/Tilt Speed", 0),
			cMax("Red1"), cMax("Green1"), cMax("Blue1"), cMax("White1"), cStat("Static CTC", 0), cStat("Static Color Macro", 0), standardShutter("255", "50"), cMax("Master"), cStat("Static Zoom", 128),
		}},
		{56, "Elation SixPar 100", "SixPar 100", "rgb", 1, 22, 1, 445, rgbauv()},
		{57, "Elation Fuze Wash Z120", "Fuze Z120", "scanner", 3, 21, 1, 451, []channelDef{
			cMax("Pan"), cStat("Static Pan Fine", 0), cMax("Tilt"), cStat("Static Tilt Fine", 0),
			cMax("Red1"), cMax("Green1"), cMax("Blue1"), cMax("White1"), cStat("Static Color Macro", 0), standardShutter("32", "75"), cMax("Master"), cStat("Static Zoom", 128), cStat("Static Pan/Tilt Speed", 0), cStat("Static Function", 0),
		}},
		{58, "Elation Dartz 360", "Dartz 360", "scanner", 3, 22, 1, 465, []channelDef{
			cMax("Pan"), cStat("Static Pan Fine", 0), cMax("Tilt"), cStat("Static Tilt Fine", 0),
			cMax("Red1"), cMax("Green1"), cMax("Blue1"), cStat("Static Color Macro", 0),
			goboWheel([]string{"8", "16", "24", "32", "40", "48", "56", "64"}, []string{"Large Reducer", "Medium Reducer", "Small Reducer", "Dot Ring", "4-Dot Square", "Triangle Dots", "Slash Bars", "Turbine Blades"}),
			cStat("Static Prism", 0), cStat("Static Prism Rotation", 0), standardShutter("32", "75"), cMax("Master"), cStat("Static Pan/Tilt Speed", 0),
		}},
		{59, "Blizzard Lighting Puck RGBAW", "Puck RGBAW", "rgb", 1, 23, 1, 479, []channelDef{cMax("Red1"), cMax("Green1"), cMax("Blue1"), cStat("Static Amber", 0), cMax("White1")}},
		{60, "Blizzard Lighting HotBox EXA", "HotBox EXA", "rgb", 1, 24, 1, 484, rgbauv()},
		{61, "ETC ColorSource PAR", "ColorSource PAR", "rgb", 1, 25, 1, 490, []channelDef{cMax("Master"), cMax("Red1"), cMax("Green1"), cMax("Blue1"), cStat("Static Lime", 0), cMax("Strobe")}},
		{62, "ETC ColorSource PAR Deep Blue", "CS PAR Deep Blue", "rgb", 1, 26, 1, 496, []channelDef{cMax("Master"), cMax("Red1"), cMax("Green1"), cMax("Blue1"), cStat("Static Lime", 0), cMax("Strobe")}},
		{63, "Chauvet Rogue R1 BeamWash", "Rogue R1 BW", "scanner", 3, 23, 2, 1, []channelDef{
			cMax("Pan"), cStat("Static Pan Fine", 0), cMax("Tilt"), cStat("Static Tilt Fine", 0), cStat("Static Pan/Tilt Speed", 0), cMax("Master"), standardShutter("20", "45"),
			cMax("Red1"), cMax("Green1"), cMax("Blue1"), cMax("White1"), cStat("Static Color Macro", 0), cStat("Static Zoom", 128), cStat("Static Control", 0),
		}},
		{64, "Chauvet Rogue R1 Wash", "Rogue R1 Wash", "scanner", 3, 24, 2, 15, []channelDef{
			cMax("Pan"), cStat("Static Pan Fine", 0), cMax("Tilt"), cStat("Static Tilt Fine", 0), cStat("Static Pan/Tilt Speed", 0), cMax("Master"), standardShutter("20", "45"),
			cMax("Red1"), cMax("Green1"), cMax("Blue1"), cMax("White1"), cStat("Static Color Macro", 0), cStat("Static Zoom", 128), cStat("Static Control", 0),
		}},
		{65, "Chauvet Rogue R2X Wash", "Rogue R2X", "scanner", 3, 25, 2, 29, []channelDef{
			cMax("Pan"), cStat("Static Pan Fine", 0), cMax("Tilt"), cStat("Static Tilt Fine", 0), cStat("Static Pan/Tilt Speed", 0), cMax("Master"), standardShutter("20", "45"),
			cMax("Red1"), cMax("Green1"), cMax("Blue1"), cMax("White1"), cStat("Static Color Macro", 0), cStat("Static CTC", 0), cStat("Static Zoom", 128), cStat("Static Control", 0),
		}},
		{66, "ADJ Hydro Beam X1", "Hydro Beam X1", "scanner", 3, 26, 2, 44, []channelDef{
			cMax("Pan"), cStat("Static Pan Fine", 0), cMax("Tilt"), cStat("Static Tilt Fine", 0),
			colorWheel("White", "0", "Red", "7", "Orange", "14", "Yellow", "21", "Green", "28", "Blue", "35", "Cyan", "42", "Pink", "49", "Lavender", "56"),
			goboWheel([]string{"6", "12", "18", "24", "30", "36", "42", "48"}, []string{"Large Reducer", "Medium Reducer", "Small Reducer", "Micro Pinpoint", "Dot Ring", "Concentric Rings", "4-Dot Square", "Turbine Blades"}),
			standardShutter("12", "75"), cMax("Master"), cStat("Static Prism", 0), cStat("Static Prism Rotation", 0), cStat("Static Focus", 128), cStat("Static Frost", 0), cStat("Static Pan/Tilt Speed", 0), cStat("Static Function", 0),
		}},
		{67, "ADJ Hydro Wash X7", "Hydro Wash X7", "scanner", 3, 27, 2, 58, []channelDef{
			cMax("Pan"), cStat("Static Pan Fine", 0), cMax("Tilt"), cStat("Static Tilt Fine", 0),
			cMax("Red1"), cMax("Green1"), cMax("Blue1"), cMax("White1"), cStat("Static Color Macro", 0), cStat("Static Color Temperature", 0), standardShutter("32", "75"), cMax("Master"), cStat("Static Zoom", 128), cStat("Static Pan/Tilt Speed", 0), cStat("Static Function", 0),
		}},
		{68, "Showtec Phantom 65 Spot", "Phantom 65", "scanner", 3, 28, 2, 73, []channelDef{
			cMax("Pan"), cMax("Tilt"), cStat("Static Pan Fine", 0), cStat("Static Tilt Fine", 0), cStat("Static Pan/Tilt Speed", 0),
			colorWheel("White", "0", "Yellow", "12", "Pink", "24", "Green", "36", "Red", "48", "Light Blue", "60", "Orange", "72", "Dark Blue", "84"),
			goboWheel([]string{"12", "24", "36", "48", "60", "72", "84"}, clubGobos),
			cStat("Static Gobo Rotation", 0), cStat("Static Prism", 0), cMax("Master"), standardShutter("5", "50"), cStat("Static Channel Function", 0), cStat("Static Built-In Program", 0),
		}},
		{69, "Showtec Spectral M800 Q4 Tour", "Spectral M800", "rgb", 1, 27, 2, 86, rgbwCh()},
		{70, "Showtec Galactic RGY-140", "Galactic RGY", "projector", 5, 15, 2, 90, []channelDef{
			progWheel("Blackout", "0", "Auto Show", "75", "Sound Active", "150", "DMX Pattern", "220"),
			colorWheel("Red", "30", "Green", "95", "Yellow (R+G)", "160", "Auto Color", "225"),
			standardStrobe(), standardRotate(), standardSpeed(), cStat("Static Pattern Selection", 0), cStat("Static Zoom", 0), cStat("Static X-Axis Rolling", 0), cStat("Static Y-Axis Rolling", 0), cStat("Static Pan/Tilt Position", 128),
		}},
		{71, "Chauvet Intimidator Spot 375Z IRC", "Spot 375Z", "scanner", 3, 29, 2, 91, []channelDef{
			cMax("Pan"), cStat("Static Pan Fine", 0), cMax("Tilt"), cStat("Static Tilt Fine", 0), cStat("Static Pan/Tilt Speed", 0),
			colorWheel("White", "0", "Yellow", "9", "Pink", "17", "Green", "25", "Red", "33", "Light Blue", "41", "Orange", "49", "Dark Blue", "57"),
			goboWheel([]string{"10", "18", "26", "34", "42", "50", "58"}, mazeGobos),
			cStat("Static Gobo Rotation", 0), cStat("Static Prism", 0), cStat("Static Focus", 128), cStat("Static Zoom", 128), standardShutter("5", "45"), cMax("Master"), cStat("Static Function", 0), cStat("Static Movement Macro", 0),
		}},
		{72, "ADJ Focus Spot 4Z", "Focus Spot 4Z", "scanner", 3, 30, 2, 106, []channelDef{
			cMax("Pan"), cStat("Static Pan Fine", 0), cMax("Tilt"), cStat("Static Tilt Fine", 0),
			colorWheel("White", "0", "Red", "9", "Orange", "17", "Yellow", "25", "Green", "33", "Blue", "41", "Light Blue", "49", "Pink", "57"),
			goboWheel([]string{"9", "17", "25", "33", "41", "49", "57", "65"}, append(proGobos, "Web Maze")),
			cStat("Static Gobo Rotation", 0), cStat("Static Prism", 0), cStat("Static Prism Rotation", 0), cStat("Static Focus", 128), cStat("Static Zoom", 128),
			standardShutter("12", "75"), cMax("Master"), cStat("Static Pan/Tilt Speed", 0), cStat("Static Function", 0), cStat("Static Dimmer Curve", 0),
		}},
		{73, "Briteq BT-Theatre 60FC", "BT-Theatre 60FC", "rgb", 1, 28, 2, 122, []channelDef{cMax("Red1"), cMax("Green1"), cMax("Blue1"), cStat("Static Amber", 0), cStat("Static Lime", 0)}},
		{74, "Briteq Stage Beamer FC", "Stage Beamer FC", "rgb", 1, 29, 2, 127, rgbwCh()},
		{75, "Briteq BT-Meteor", "BT-Meteor", "scanner", 3, 31, 2, 131, []channelDef{
			cMax("Pan"), cMax("Tilt"), cStat("Static Pan/Tilt Speed", 0), cMax("Master"), standardShutter("15", "75"), cMax("Red1"), cMax("Green1"), cMax("Blue1"), cMax("White1"), cStat("Static Color Macro", 0), cStat("Static Auto Show", 0),
		}},
		{76, "JB Systems COB-4Bar", "COB-4Bar", "rgb", 1, 30, 2, 142, []channelDef{cMax("Red1"), cMax("Green1"), cMax("Blue1"), cMax("Master"), cMax("Strobe")}},
		{77, "JB Systems Dynamo 250", "Dynamo 250", "scanner", 3, 32, 2, 147, []channelDef{
			cMax("Pan"), cMax("Tilt"), standardShutter("12", "100"),
			goboWheel([]string{"24", "48", "72", "96", "120", "144", "168", "192", "216"}, append(clubGobos, "Cross Bars", "Tunnel")),
		}},
		{78, "JB Systems Lounge Laser DMX", "Lounge Laser", "projector", 5, 16, 2, 151, []channelDef{
			progWheel("Blackout", "0", "Auto Show", "75", "Sound Active", "150", "Manual Pattern", "220"),
			cStat("Static Laser Color", 0), standardStrobe(), standardRotate(), standardSpeed(), cStat("Static Horizontal Movement", 0), cStat("Static Vertical Movement", 0), cStat("Static Zoom", 0), cStat("Static Pattern Selection", 0),
		}},
		{79, "Laserworld EL-230RGB MK2", "EL-230RGB", "projector", 5, 17, 2, 160, []channelDef{
			progWheel("Blackout", "0", "Auto Mode", "75", "Sound Mode", "150", "DMX Pattern", "220"),
			colorWheel("Red", "25", "Green", "60", "Blue", "95", "Yellow", "130", "Cyan", "165", "Magenta", "200", "White (RGB)", "240"),
			standardStrobe(), standardRotate(), standardSpeed(), cStat("Static Pattern Selection", 0), cStat("Static Zoom", 0), cStat("Static Horizontal Position", 128), cStat("Static Vertical Position", 128),
		}},
		{80, "Laserworld DS-1000RGB MK4", "DS-1000RGB", "projector", 5, 18, 2, 169, []channelDef{
			progWheel("Blackout", "0", "Auto Show", "75", "Sound Active", "150", "DMX Pattern", "220"),
			colorWheel("Red", "25", "Green", "60", "Blue", "95", "Yellow", "130", "Cyan", "165", "Magenta", "200", "White (RGB)", "240"),
			standardStrobe(), standardRotate(), standardSpeed(), cStat("Static Pattern Selection", 0), cStat("Static Zoom", 0), cStat("Static X-Axis Rolling", 0), cStat("Static Y-Axis Rolling", 0),
			cStat("Static Horizontal Position", 128), cStat("Static Vertical Position", 128), cStat("Static Scan Speed", 128),
		}},
		{81, "Ayrton MagicBlade R", "MagicBlade R", "scanner", 3, 33, 2, 181, []channelDef{
			cMax("Pan"), cMax("Tilt"), cStat("Static Pan/Tilt Speed", 0), cStat("Static Pan Continuous Rotation", 0), cStat("Static Tilt Continuous Rotation", 0),
			cMax("Red1"), cMax("Green1"), cMax("Blue1"), cMax("White1"), cStat("Static Color Macro", 0), standardShutter("15", "65"), cMax("Master"),
			cStat("Static Chase Pattern", 0), cStat("Static Chase Speed", 0), cStat("Static Chase Fade", 0), cStat("Static Color Dimmer", 255), cStat("Static CTC", 0), cStat("Static Global Reset", 0),
		}},
		{82, "Ayrton Mistral", "Mistral", "scanner", 3, 34, 2, 199, []channelDef{
			cMax("Pan"), cStat("Static Pan Fine", 0), cMax("Tilt"), cStat("Static Tilt Fine", 0), cStat("Static Pan/Tilt Speed", 0),
			standardShutter("15", "65"), cMax("Master"), cStat("Static Zoom", 128), cStat("Static Focus", 128),
			colorWheel("White", "0", "Red", "10", "Orange", "18", "Yellow", "26", "Green", "34", "Cyan", "42", "Blue", "50", "Magenta", "58"),
			cStat("Static Cyan", 0), cStat("Static Magenta", 0), cStat("Static Yellow", 0), cStat("Static CTO", 0),
			goboWheel([]string{"10", "18", "26", "34", "42", "50", "58"}, proGobos),
			cStat("Static Gobo Rotation", 0), cStat("Static Fixed Gobo Wheel", 0), cStat("Static Animation Wheel", 0), cStat("Static Animation Rotation", 0),
			cStat("Static Iris", 0), cStat("Static Prism", 0), cStat("Static Prism Rotation", 0), cStat("Static Frost", 0), cStat("Static Prism 2", 0), cStat("Static Frost 2", 0), cStat("Static Control", 0),
		}},
		{83, "GLP impression X4 Bar 20", "X4 Bar 20", "rgb", 1, 31, 2, 225, []channelDef{
			cStat("Static Reserved 1", 0), cStat("Static Reserved 2", 0), cStat("Static Tilt", 128), cStat("Static Reserved 4", 0), cStat("Static Set 1 Color", 0),
			cMax("Red1"), cMax("Green1"), cMax("Blue1"), cMax("White1"), cMax("Strobe"), cMax("Master"),
			cStat("Static CTO", 0), cStat("Static Special", 0), cStat("Static Crossfade", 0), cStat("Static Pattern Movement", 0), cStat("Static Zoom", 128),
			cStat("Static Set 1 Pattern", 0), cStat("Static Pixel Select 1-8", 0), cStat("Static Pixel Select 9-16", 0), cStat("Static Pixel Select 17-20", 0),
		}},
		{84, "GLP impression X4 S", "X4 S Wash", "scanner", 3, 35, 2, 245, []channelDef{
			cMax("Pan"), cStat("Static Pan Fine", 0), cMax("Tilt"), cStat("Static Tilt Fine", 0), cStat("Static Color Preset", 0),
			cMax("Red1"), cMax("Green1"), cMax("Blue1"), cMax("White1"), standardShutter("255", "50"), cMax("Master"), cStat("Static CTO", 0), cStat("Static Special", 0), cStat("Static Zoom", 128),
		}},
		{85, "Chauvet Maverick MK2 Spot", "Maverick MK2", "scanner", 3, 36, 2, 259, []channelDef{
			cMax("Pan"), cStat("Static Pan Fine", 0), cMax("Tilt"), cStat("Static Tilt Fine", 0), cStat("Static Pan/Tilt Speed", 0), cMax("Master"), standardShutter("20", "45"),
			cStat("Static Cyan", 0), cStat("Static Magenta", 0), cStat("Static Yellow", 0), cStat("Static CTO", 0),
			colorWheel("White", "0", "Dark Red", "7", "Orange", "14", "Yellow", "21", "Green", "28", "Aquamarine", "35", "Blue", "42", "Pink", "49"),
			goboWheel([]string{"8", "16", "24", "32", "40", "48", "56"}, proGobos),
			cStat("Static Gobo Rotation", 0), cStat("Static Gobo Wheel 2", 0), cStat("Static Focus", 128), cStat("Static Focus Auto", 0), cStat("Static Zoom", 128),
			cStat("Static Prism", 0), cStat("Static Prism Rotation", 0), cStat("Static Iris", 0), cStat("Static Frost", 0), cStat("Static Virtual Strobe", 0), cStat("Static Control", 0),
		}},
		{86, "Chauvet Maverick Force S Spot", "Force S Spot", "scanner", 3, 37, 2, 283, []channelDef{
			cMax("Pan"), cStat("Static Pan Fine", 0), cMax("Tilt"), cStat("Static Tilt Fine", 0), cStat("Static Pan/Tilt Speed", 0), cMax("Master"), standardShutter("20", "45"),
			cStat("Static Cyan", 0), cStat("Static Magenta", 0), cStat("Static Yellow", 0), cStat("Static CTO", 0),
			colorWheel("White", "0", "Red", "7", "Orange", "14", "Yellow", "21", "Green", "28", "Cyan", "35", "Blue", "42", "Magenta", "49"),
			goboWheel([]string{"8", "16", "24", "32", "40", "48", "56"}, proGobos),
			cStat("Static Gobo Rotation", 0), cStat("Static Gobo Wheel 2", 0), cStat("Static Focus", 128), cStat("Static Zoom", 128),
			cStat("Static Prism", 0), cStat("Static Prism Rotation", 0), cStat("Static Iris", 0), cStat("Static Frost", 0), cStat("Static Control", 0),
		}},
		{87, "ADJ Stinger Star", "Stinger Star", "projector", 5, 19, 2, 305, []channelDef{
			progWheel("Blackout", "0", "Show 1", "35", "Show 2", "75", "Show 3", "115", "Auto Show", "175", "Sound Active", "235"),
			colorWheel("Red", "20", "Green", "45", "Blue", "70", "White", "95", "Amber", "120", "Pink", "145", "All Colors", "220"),
			standardStrobe(), standardRotate(), standardSpeed(), cStat("Static Laser", 0), cStat("Static Laser Strobe", 0), cStat("Static Laser Rotation", 0), cStat("Static UV", 0), cStat("Static Dimmer Curve", 0),
		}},
		{88, "ADJ Dekker LED", "Dekker LED", "projector", 5, 20, 2, 315, []channelDef{
			colorWheel("Blackout", "0", "Red", "20", "Green", "45", "Blue", "70", "White", "95", "Red + Green", "120", "Green + Blue", "145", "Blue + White", "170", "RGBW All", "220"),
			standardRotate(),
		}},
		{89, "ADJ Royal 3D II", "Royal 3D II", "projector", 5, 21, 2, 317, []channelDef{
			progWheel("Blackout", "0", "Pattern 1", "45", "Pattern 2", "105", "Auto Show", "175", "Sound Active", "235"),
			cStat("Static Violet Laser", 0), cStat("Static Green Laser", 0), standardRotate(), cStat("Static Rotation 2", 0),
		}},
		{90, "GLP impression X4", "impression X4", "scanner", 3, 38, 2, 322, []channelDef{
			cMax("Pan"), cStat("Static Pan Fine", 0), cMax("Tilt"), cStat("Static Tilt Fine", 0), cStat("Static Color Preset", 0),
			cMax("Red1"), cMax("Green1"), cMax("Blue1"), cMax("White1"), standardShutter("255", "50"), cMax("Master"), cStat("Static CTO", 0), cStat("Static Special", 0), cStat("Static Zoom", 128),
		}},
		{91, "Chauvet Kinta FX", "Kinta FX", "projector", 5, 22, 2, 336, []channelDef{
			progWheel("Blackout", "0", "Derby Only", "15", "Laser Only", "35", "Strobe Only", "55", "Derby + Strobe", "75", "Derby + Laser", "95", "Laser + Strobe", "115", "All Effects", "135", "Auto Show", "175", "Sound Active", "225"),
			colorWheel("Blackout", "0", "Red", "15", "Green", "30", "Blue", "45", "White", "60", "RGBW All", "180", "Auto Color", "225"),
			standardSpeed(), standardStrobe(), standardRotate(), cStat("Static Laser", 0), cStat("Static Laser Strobe", 0), cStat("Static Laser Motor", 0), cStat("Static Strobe White", 0),
		}},
		{92, "Chauvet Mini Kinta IRC", "Mini Kinta", "projector", 5, 23, 2, 345, []channelDef{
			colorWheel("Blackout", "0", "Red", "15", "Green", "30", "Blue", "45", "White", "60", "RGBW All", "180", "Auto Color", "225"),
			standardStrobe(), standardRotate(), progWheel("Manual", "0", "Auto Show", "100", "Sound Active", "210"),
		}},
		{93, "Chauvet Scorpion Dual", "Scorpion Dual", "projector", 5, 24, 2, 349, []channelDef{
			progWheel("Blackout", "0", "Auto Show", "75", "Sound Active", "150", "DMX Pattern", "220"),
			cStat("Static Laser Color", 0), standardStrobe(), cStat("Static Pattern Selection", 0), cStat("Static Zoom", 0), cStat("Static Y-Axis Rolling", 0), cStat("Static X-Axis Rolling", 0), standardRotate(), cStat("Static Pan Position", 128), cStat("Static Tilt Position", 128),
		}},
		{94, "Chauvet Wash FX Hex", "Wash FX Hex", "rgb", 1, 32, 2, 359, rgbauv()},
		{95, "ADJ Quad Phase HP", "Quad Phase HP", "projector", 5, 25, 2, 365, []channelDef{
			colorWheel("Blackout", "0", "Red", "20", "Green", "40", "Blue", "60", "White", "80", "Red + Green", "100", "Green + Blue", "120", "Blue + White", "140", "RGBW All", "220"),
			standardRotate(), standardStrobe(), cMax("Master"),
		}},
		{96, "ADJ Galaxian 3D", "Galaxian 3D", "projector", 5, 26, 2, 369, []channelDef{
			progWheel("Blackout", "0", "Auto Show", "75", "Sound Active", "150", "Manual Laser", "220"),
			cStat("Static Red Laser", 0), cStat("Static Green Laser", 0), standardRotate(), cStat("Static Rotation 2", 0),
		}},
		{97, "Chauvet Scorpion Bar RG", "Scorpion Bar", "projector", 5, 27, 2, 374, []channelDef{
			progWheel("Blackout", "0", "Auto Fast", "45", "Auto Slow", "95", "Sound Fast", "145", "Sound Slow", "195", "Random", "240"),
			colorWheel("Red", "30", "Green", "95", "Yellow (R+G)", "160", "Auto Color", "225"),
			standardStrobe(), standardRotate(), standardSpeed(), cStat("Static Laser 2 Motor", 0), cStat("Static Pattern Selection", 0), cStat("Static X-Axis Position", 128), cStat("Static Y-Axis Position", 128),
		}},
		{98, "ADJ Ultra Bar 12", "Ultra Bar 12", "rgb", 1, 33, 2, 383, rgbCh()},
		{99, "BeamZ Fuze75S", "Fuze75S", "scanner", 3, 39, 2, 386, []channelDef{
			cMax("Pan"), cStat("Static Pan Fine", 0), cMax("Tilt"), cStat("Static Tilt Fine", 0), cStat("Static Pan/Tilt Speed", 0), cMax("Master"), standardShutter("12", "75"),
			colorWheel("White", "0", "Red", "12", "Orange", "24", "Yellow", "36", "Green", "48", "Blue", "60", "Light Blue", "72", "Pink", "84"),
			goboWheel([]string{"12", "24", "36", "48", "60", "72", "84"}, clubGobos),
			cStat("Static Gobo Rotation", 0), cStat("Static Prism", 0),
		}},
		{100, "BeamZ Pandora 1200 TTL", "Pandora 1200", "projector", 5, 28, 2, 397, []channelDef{
			progWheel("Blackout", "0", "Auto Show", "75", "Sound Active", "150", "DMX Pattern", "220"),
			cStat("Static Pattern Group", 0), cStat("Static Pattern Selection", 0), cStat("Static Zoom", 0), cStat("Static X-Axis Rolling", 0), cStat("Static Y-Axis Rolling", 0),
			standardRotate(), cStat("Static Horizontal Position", 128), cStat("Static Vertical Position", 128), cStat("Static Laser Color", 0), standardStrobe(), standardSpeed(),
		}},
	}
}
func main() {
	var sb strings.Builder
	sb.WriteString("fixtures:\n")
	for _, f := range buildFixtures() {
		fmt.Fprintf(&sb, "  - id: %d\n", f.ID)
		fmt.Fprintf(&sb, "    name: %s\n", f.Name)
		fmt.Fprintf(&sb, "    label: %s\n", f.Label)
		fmt.Fprintf(&sb, "    type: %s\n", f.Type)
		fmt.Fprintf(&sb, "    group: %d\n", f.Group)
		fmt.Fprintf(&sb, "    number: %d\n", ((f.Number-1)%8)+1)
		fmt.Fprintf(&sb, "    universe: %d\n", f.Universe)
		fmt.Fprintf(&sb, "    address: %d\n", f.Address)
		sb.WriteString("    channels:\n")
		for chIdx, ch := range f.Channels {
			fmt.Fprintf(&sb, "      - number: %d\n", chIdx+1)
			fmt.Fprintf(&sb, "        name: %s\n", ch.Name)
			if ch.MaxDegrees > 0 {
				fmt.Fprintf(&sb, "        maxdegrees: %d\n", ch.MaxDegrees)
			}
			if ch.Value != nil {
				fmt.Fprintf(&sb, "        value: %d\n", *ch.Value)
			}
			if len(ch.Settings) > 0 {
				sb.WriteString("        settings:\n")
				for sIdx, s := range ch.Settings {
					fmt.Fprintf(&sb, "          - number: %d\n", sIdx+1)
					fmt.Fprintf(&sb, "            name: %s\n", s.Name)
					fmt.Fprintf(&sb, "            value: %q\n", s.Value)
					if s.Gobo != "" {
						fmt.Fprintf(&sb, "            gobo: %s\n", s.Gobo)
					}
				}
			}
		}
	}
	if err := os.WriteFile("fixtures.yaml", []byte(sb.String()), 0644); err != nil {
		fmt.Fprintf(os.Stderr, "failed to write fixtures.yaml: %v\n", err)
		os.Exit(1)
	}
	fmt.Println("Successfully generated fixtures.yaml with 100 fixtures.")
}
