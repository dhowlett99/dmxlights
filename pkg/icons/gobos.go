package icons

import (
	"fmt"
	"image/color"
	"strings"

	"fyne.io/fyne/v2"
)

var GoboIconNames = []string{
	"None",
	// Existing ADJ Comscan LED Gobos
	"Open (White)",
	"Gobo 1 (Yellow Swirl)",
	"Gobo 2 (Red Rose)",
	"Gobo 3 (Green Slash)",
	"Gobo 4 (Blue Burst)",
	"Gobo 5 (RGB Commas)",
	"Gobo 6 (Magenta Dots)",
	"Gobo 7 (Light Blue Mesh)",
	"Gobo 8 (Magenta/Blue Ring)",
	// Standard & Claypaky Sharpy Library Gobos
	"Open",
	"Gobo 1 (Large Reducer)",
	"Gobo 2 (Medium Reducer)",
	"Gobo 3 (Small Reducer)",
	"Gobo 4 (Micro Pinpoint)",
	"Gobo 5 (Dot Ring)",
	"Gobo 6 (Concentric Rings)",
	"Gobo 7 (4-Dot Square)",
	"Gobo 8 (Triangle Dots)",
	"Gobo 9 (Starburst)",
	"Gobo 10 (Slash Bars)",
	"Gobo 11 (Turbine Blades)",
	"Gobo 12 (Multi-Dot Cluster)",
	"Inno Gobo 1",
	"Inno Gobo 2",
	"Inno Gobo 3",
	"Inno Gobo 4",
	"Inno Gobo 5",
	"Inno Gobo 6",
	"Inno Gobo 7",
	"Tunnel",
	"Fan Blades",
	"Star Circle",
	"Triangle Holes",
	"Broken Ring",
	"Spiral",
	"Cross Bars",
	"Sunburst",
	"Web Maze",
	"Shatter Shards",
	"Wave Ribbons",
}

func GetGoboIcon(name string) fyne.Resource {

	fmt.Printf("-----> Gobo Name is %s\n", name)
	name = strings.ReplaceAll(name, ".", " ")

	switch name {
	// Existing ADJ Comscan LED Gobos
	case "Open (White)", "White Circle":
		return resourceComscanGobo0OpenSvg
	case "Gobo 1 (Yellow Swirl)", "Yellow Cluster":
		return resourceComscanGobo1YellowSvg
	case "Gobo 2 (Red Rose)", "Red Swirl":
		return resourceComscanGobo2RedSvg
	case "Gobo 3 (Green Slash)", "Green Strips":
		return resourceComscanGobo3GreenSvg
	case "Gobo 4 (Blue Burst)", "Blue Star":
		return resourceComscanGobo4BlueSvg
	case "Gobo 5 (RGB Commas)", "Multi Color Coma", "MultiColor Coma":
		return resourceComscanGobo5RGBSvg
	case "Gobo 6 (Magenta Dots)", "Purple Bub":
		return resourceComscanGobo6MagentaSvg
	case "Gobo 7 (Light Blue Mesh)", "Cyan World":
		return resourceComscanGobo7LightBlueSvg
	case "Gobo 8 (Magenta/Blue Ring)", "Blue Circle":
		return resourceComscanGobo8SplitRingSvg

	// Claypaky Sharpy Gobos
	case "Open":
		return resourceGoboOpenSvg
	case "Gobo 1 (Large Reducer)":
		return resourceSharpyGobo1LargeReducerSvg
	case "Gobo 2 (Medium Reducer)":
		return resourceSharpyGobo2MediumReducerSvg
	case "Gobo 3 (Small Reducer)":
		return resourceSharpyGobo3SmallReducerSvg
	case "Gobo 4 (Micro Pinpoint)":
		return resourceSharpyGobo4MicroPinpointSvg
	case "Gobo 5 (Dot Ring)":
		return resourceSharpyGobo5DotRingSvg
	case "Gobo 6 (Concentric Rings)":
		return resourceSharpyGobo6ConcentricRingsSvg
	case "Gobo 7 (4-Dot Square)":
		return resourceSharpyGobo7FourDotSquareSvg
	case "Gobo 8 (Triangle Dots)":
		return resourceSharpyGobo8TriangleDotsSvg
	case "Gobo 9 (Starburst)":
		return resourceSharpyGobo9StarburstSvg
	case "Gobo 10 (Slash Bars)":
		return resourceSharpyGobo10SlashBarsSvg
	case "Gobo 11 (Turbine Blades)":
		return resourceSharpyGobo11TurbineBladesSvg
	case "Gobo 12 (Multi-Dot Cluster)":
		return resourceSharpyGobo12MultiDotClusterSvg

	// ADJ Inno Pocket Spot (7 Fixed Gobos + Open)
	case "Inno Gobo 1":
		return resourceInnoPocketGobo1BrokenRingSvg
	case "Inno Gobo 2":
		return resourceInnoPocketGobo2ParallelBarsSvg
	case "Inno Gobo 3":
		return resourceInnoPocketGobo3TriDotsSvg
	case "Inno Gobo 4":
		return resourceInnoPocketGobo4PinwheelSvg
	case "Inno Gobo 5":
		return resourceInnoPocketGobo5StarburstSvg
	case "Inno Gobo 6":
		return resourceInnoPocketGobo6PixelBreakupSvg
	case "Inno Gobo 7":
		return resourceInnoPocketGobo7DotClusterSvg

	// Standard Reusable Library Gobos (supports both bare & "Gobo N (...)" labels)
	case "Tunnel", "Gobo 1 (Tunnel)", "Gobo 5 (Tunnel)", "Gobo 7 (Tunnel)":
		return resourceGoboTunnelSvg
	case "Fan Blades", "Gobo 2 (Fan Blades)", "Gobo 4 (Fan Blades)", "Gobo 5 (Fan Blades)":
		return resourceGoboFanBladesSvg
	case "Star Circle", "Gobo 1 (Star Circle)", "Gobo 2 (Star Circle)", "Gobo 3 (Star Circle)":
		return resourceGoboStarCircleSvg
	case "Triangle Holes", "Gobo 2 (Triangle Holes)", "Gobo 5 (Triangle Holes)":
		return resourceGoboTriangleHolesSvg
	case "Broken Ring", "Gobo 3 (Broken Ring)", "Gobo 4 (Broken Ring)":
		return resourceGoboBrokenRingSvg
	case "Spiral", "Gobo 6 (Spiral)", "Gobo 7 (Spiral)":
		return resourceGoboSpiralSvg
	case "Cross Bars", "Gobo 2 (Cross Bars)":
		return resourceGoboCrossBarsSvg
	case "Sunburst", "Gobo 3 (Sunburst)", "Gobo 4 (Sunburst)", "Gobo 7 (Sunburst)":
		return resourceGoboSunburstSvg
	case "Web Maze", "Gobo 1 (Web Maze)":
		return resourceGoboWebMazeSvg
	case "Shatter Shards", "Gobo 5 (Shatter Shards)", "Gobo 7 (Shatter Shards)":
		return resourceGoboShatterShardsSvg
	case "Wave Ribbons", "Gobo 6 (Wave Ribbons)":
		return resourceGoboWaveRibbonsSvg
	default:
		return nil
	}
}

// GetTintedGoboIcon returns the gobo SVG resource with white cutouts (#ffffff)
// tinted to the scanner's selected beam color so the color shines through the gobo mask.
func GetTintedGoboIcon(name string, col color.RGBA) fyne.Resource {
	base := GetGoboIcon(name)
	if base == nil {
		return nil
	}
	// If color is unset/black or pure white, return the base resource as-is.
	if (col.R == 0 && col.G == 0 && col.B == 0) || (col.R == 255 && col.G == 255 && col.B == 255) {
		return base
	}

	hex := fmt.Sprintf("#%02x%02x%02x", col.R, col.G, col.B)
	tintedSVG := strings.ReplaceAll(string(base.Content()), "#ffffff", hex)
	return fyne.NewStaticResource(fmt.Sprintf("%s_%02x%02x%02x.svg", base.Name(), col.R, col.G, col.B), []byte(tintedSVG))
}

// ComscanGobo represents a single slot on the ADJ Comscan LED color/gobo wheel.
type ComscanGobo struct {
	Name     string
	DMXStart uint8
	DMXEnd   uint8
	Resource fyne.Resource
}

// ComscanGobos provides an ordered slice (0 = Open, 1–8 = Gobos 1–8) for UI lists or DMX lookups.
var ComscanGobos = []ComscanGobo{
	{Name: "Open (White)", DMXStart: 0, DMXEnd: 7, Resource: resourceComscanGobo0OpenSvg},
	{Name: "Gobo 1 (Yellow Swirl)", DMXStart: 8, DMXEnd: 14, Resource: resourceComscanGobo1YellowSvg},
	{Name: "Gobo 2 (Red Rose)", DMXStart: 15, DMXEnd: 21, Resource: resourceComscanGobo2RedSvg},
	{Name: "Gobo 3 (Green Slash)", DMXStart: 22, DMXEnd: 28, Resource: resourceComscanGobo3GreenSvg},
	{Name: "Gobo 4 (Blue Burst)", DMXStart: 29, DMXEnd: 35, Resource: resourceComscanGobo4BlueSvg},
	{Name: "Gobo 5 (RGB Commas)", DMXStart: 36, DMXEnd: 42, Resource: resourceComscanGobo5RGBSvg},
	{Name: "Gobo 6 (Magenta Dots)", DMXStart: 43, DMXEnd: 49, Resource: resourceComscanGobo6MagentaSvg},
	{Name: "Gobo 7 (Light Blue Mesh)", DMXStart: 50, DMXEnd: 56, Resource: resourceComscanGobo7LightBlueSvg},
	{Name: "Gobo 8 (Magenta/Blue Ring)", DMXStart: 57, DMXEnd: 63, Resource: resourceComscanGobo8SplitRingSvg},
}

func GoboResourceForDMX(dmxVal uint8) fyne.Resource {
	v := dmxVal % 64
	for _, g := range ComscanGobos {
		if v >= g.DMXStart && v <= g.DMXEnd {
			return g.Resource
		}
	}
	return resourceComscanGobo0OpenSvg
}

var resourceComscanGobo0OpenSvg = &fyne.StaticResource{
	StaticName: "comscan_gobo_0_open.svg",
	StaticContent: []byte(`<svg xmlns="http://w3.org" viewBox="0 0 100 100" width="100" height="100">
  <circle cx="50" cy="50" r="48" fill="#050507" stroke="#2b2b36" stroke-width="2"/>
  <circle cx="50" cy="50" r="44" fill="#ffffff"/>
</svg>`),
}

var resourceComscanGobo1YellowSvg = &fyne.StaticResource{
	StaticName: "comscan_gobo_1_yellow.svg",
	StaticContent: []byte(`<svg xmlns="http://w3.org" viewBox="0 0 100 100" width="100" height="100">
  <defs><clipPath id="c1"><circle cx="50" cy="50" r="44"/></clipPath></defs>
  <circle cx="50" cy="50" r="48" fill="#050507" stroke="#2b2b36" stroke-width="2"/>
  <g clip-path="url(#c1)">
    <circle cx="50" cy="50" r="44" fill="#ffea00"/>
    <g fill="#050507">
      <path d="M29,27 C18,27 12,36 16,45 C18,52 25,54 30,49 C34,44 43,46 49,53 L55,46 C46,35 38,27 29,27 Z"/>
      <path d="M82,43 C86,33 81,24 71,23 C63,23 59,29 61,35 C63,41 58,49 49,52 L52,60 C66,56 77,52 82,43 Z"/>
      <path d="M42,82 C48,91 59,90 64,82 C68,75 65,69 59,68 C52,67 47,59 49,49 L41,48 C38,62 37,74 42,82 Z"/>
    </g>
  </g>
</svg>`),
}

var resourceComscanGobo2RedSvg = &fyne.StaticResource{
	StaticName: "comscan_gobo_2_red.svg",
	StaticContent: []byte(`<svg xmlns="http://w3.org" viewBox="0 0 100 100" width="100" height="100">
  <defs><clipPath id="c2"><circle cx="50" cy="50" r="44"/></clipPath></defs>
  <circle cx="50" cy="50" r="48" fill="#050507" stroke="#2b2b36" stroke-width="2"/>
  <g clip-path="url(#c2)">
    <circle cx="50" cy="50" r="44" fill="#ff1744"/>
    <g fill="none" stroke="#050507" stroke-width="5" stroke-linecap="round">
      <path d="M50,50 m-3.5,0 a3.5,3.5 0 1,1 7,0 a9.5,9.5 0 1,1 -19,0 a16.5,16.5 0 1,1 33,0 a23.5,23.5 0 1,1 -47,0 a31.5,31.5 0 1,1 63,0"/>
      <path d="M20,34 C28,18 48,10 66,16" stroke-width="5.5"/>
      <path d="M81,64 C73,82 53,90 34,84" stroke-width="5.5"/>
    </g>
  </g>
</svg>`),
}

var resourceComscanGobo3GreenSvg = &fyne.StaticResource{
	StaticName: "comscan_gobo_3_green.svg",
	StaticContent: []byte(`<svg xmlns="http://w3.org" viewBox="0 0 100 100" width="100" height="100">
  <defs><clipPath id="c3"><circle cx="50" cy="50" r="44"/></clipPath></defs>
  <circle cx="50" cy="50" r="48" fill="#050507" stroke="#2b2b36" stroke-width="2"/>
  <g clip-path="url(#c3)">
    <circle cx="50" cy="50" r="44" fill="#00c853"/>
    <g fill="#050507">
      <polygon points="17,19 29,10 62,87 50,92"/>
      <polygon points="39,8 53,8 82,80 71,87"/>
      <polygon points="64,10 82,20 90,52 83,64"/>
      <polygon points="10,40 19,31 40,88 27,85"/>
    </g>
  </g>
</svg>`),
}

var resourceComscanGobo4BlueSvg = &fyne.StaticResource{
	StaticName: "comscan_gobo_4_blue.svg",
	StaticContent: []byte(`<svg xmlns="http://w3.org" viewBox="0 0 100 100" width="100" height="100">
  <defs><clipPath id="c4"><circle cx="50" cy="50" r="44"/></clipPath></defs>
  <circle cx="50" cy="50" r="48" fill="#050507" stroke="#2b2b36" stroke-width="2"/>
  <g clip-path="url(#c4)">
    <circle cx="50" cy="50" r="44" fill="#00b0ff"/>
    <g stroke="#050507" stroke-width="3">
      <line x1="50" y1="4" x2="50" y2="96"/>
      <line x1="4" y1="50" x2="96" y2="50"/>
      <line x1="17" y1="17" x2="83" y2="83"/>
      <line x1="83" y1="17" x2="17" y2="83"/>
      <line x1="32" y1="8" x2="68" y2="92"/>
      <line x1="68" y1="8" x2="32" y2="92"/>
      <line x1="8" y1="32" x2="92" y2="68"/>
      <line x1="92" y1="32" x2="8" y2="68"/>
    </g>
    <circle cx="50" cy="50" r="4.5" fill="#050507"/>
  </g>
</svg>`),
}

var resourceComscanGobo5RGBSvg = &fyne.StaticResource{
	StaticName: "comscan_gobo_5_rgb.svg",
	StaticContent: []byte(`<svg xmlns="http://w3.org" viewBox="0 0 100 100" width="100" height="100">
  <defs><clipPath id="c5"><circle cx="50" cy="50" r="44"/></clipPath></defs>
  <circle cx="50" cy="50" r="48" fill="#050507" stroke="#2b2b36" stroke-width="2"/>
  <g clip-path="url(#c5)">
    <path d="M50,50 L2,2 L98,2 Z" fill="#ff1744"/>
    <path d="M50,50 L2,2 L2,50 Z" fill="#ff1744"/>
    <path d="M50,50 L2,50 L2,98 L50,98 Z" fill="#00c853"/>
    <path d="M50,50 L98,2 L98,98 L50,98 Z" fill="#00b0ff"/>
    <g fill="#050507">
      <path d="M38,21 C46,16 58,20 60,29 C62,36 57,41 52,38 C46,34 44,28 38,26 C33,25 34,23 38,21 Z"/>
      <path d="M24,44 C18,52 19,65 27,70 C33,74 39,70 37,64 C34,58 35,51 39,46 C41,42 27,39 24,44 Z"/>
      <path d="M74,51 C79,60 74,72 66,75 C59,76 53,72 58,67 C62,61 66,55 66,49 C66,45 72,46 74,51 Z"/>
    </g>
  </g>
</svg>`),
}

var resourceComscanGobo6MagentaSvg = &fyne.StaticResource{
	StaticName: "comscan_gobo_6_magenta.svg",
	StaticContent: []byte(`<svg xmlns="http://w3.org" viewBox="0 0 100 100" width="100" height="100">
  <defs><clipPath id="c6"><circle cx="50" cy="50" r="44"/></clipPath></defs>
  <circle cx="50" cy="50" r="48" fill="#050507" stroke="#2b2b36" stroke-width="2"/>
  <g clip-path="url(#c6)">
    <circle cx="50" cy="50" r="44" fill="#f50057"/>
    <g fill="#050507">
      <circle cx="50" cy="50" r="7.5"/>
      <circle cx="50" cy="22" r="7"/>
      <circle cx="73" cy="33" r="6.5"/>
      <circle cx="75" cy="60" r="7.5"/>
      <circle cx="55" cy="78" r="6.5"/>
      <circle cx="31" cy="72" r="7.5"/>
      <circle cx="25" cy="46" r="7"/>
      <circle cx="34" cy="24" r="4.5"/>
      <circle cx="66" cy="17" r="4"/>
      <circle cx="85" cy="46" r="4"/>
      <circle cx="73" cy="78" r="4"/>
      <circle cx="42" cy="87" r="4"/>
      <circle cx="17" cy="61" r="4"/>
      <circle cx="20" cy="32" r="3.5"/>
    </g>
  </g>
</svg>`),
}

var resourceComscanGobo7LightBlueSvg = &fyne.StaticResource{
	StaticName: "comscan_gobo_7_lightblue.svg",
	StaticContent: []byte(`<svg xmlns="http://w3.org" viewBox="0 0 100 100" width="100" height="100">
  <defs><clipPath id="c7"><circle cx="50" cy="50" r="44"/></clipPath></defs>
  <circle cx="50" cy="50" r="48" fill="#050507" stroke="#2b2b36" stroke-width="2"/>
  <g clip-path="url(#c7)">
    <circle cx="50" cy="50" r="44" fill="#40c4ff"/>
    <g fill="none" stroke="#050507" stroke-width="3.8" stroke-linejoin="round">
      <polygon points="39,32 62,30 69,51 52,65 32,53"/>
      <line x1="39" y1="32" x2="22" y2="12"/>
      <line x1="62" y1="30" x2="78" y2="10"/>
      <line x1="69" y1="51" x2="96" y2="53"/>
      <line x1="52" y1="65" x2="57" y2="95"/>
      <line x1="32" y1="53" x2="6" y2="60"/>
      <line x1="50" y1="6" x2="52" y2="31"/>
      <line x1="15" y1="35" x2="36" y2="42"/>
      <line x1="66" y1="40" x2="90" y2="30"/>
      <line x1="60" y1="59" x2="83" y2="81"/>
      <line x1="41" y1="60" x2="24" y2="86"/>
      <circle cx="50" cy="50" r="30"/>
    </g>
  </g>
</svg>`),
}

var resourceComscanGobo8SplitRingSvg = &fyne.StaticResource{
	StaticName: "comscan_gobo_8_splitring.svg",
	StaticContent: []byte(`<svg xmlns="http://w3.org" viewBox="0 0 100 100" width="100" height="100">
  <defs><clipPath id="c8"><circle cx="50" cy="50" r="44"/></clipPath></defs>
  <circle cx="50" cy="50" r="48" fill="#050507" stroke="#2b2b36" stroke-width="2"/>
  <g clip-path="url(#c8)">
    <rect x="4" y="4" width="46" height="92" fill="#f50057"/>
    <rect x="50" y="4" width="46" height="92" fill="#00b0ff"/>
    <circle cx="50" cy="50" r="33" fill="none" stroke="#050507" stroke-width="8"/>
    <circle cx="50" cy="50" r="10" fill="#050507"/>
  </g>
</svg>`),
}
var resourceGoboOpenSvg = &fyne.StaticResource{
	StaticName: "gobo_open.svg",
	StaticContent: []byte(`<svg xmlns="http://w3.org" viewBox="0 0 100 100" width="100" height="100">
  <circle cx="50" cy="50" r="48" fill="#050507" stroke="#2b2b36" stroke-width="2"/>
  <circle cx="50" cy="50" r="40" fill="#ffffff"/>
</svg>`),
}

var resourceSharpyGobo1LargeReducerSvg = &fyne.StaticResource{
	StaticName: "sharpy_gobo_1_large_reducer.svg",
	StaticContent: []byte(`<svg xmlns="http://w3.org" viewBox="0 0 100 100" width="100" height="100">
  <circle cx="50" cy="50" r="48" fill="#050507" stroke="#2b2b36" stroke-width="2"/>
  <circle cx="50" cy="50" r="32" fill="#ffffff"/>
</svg>`),
}

var resourceSharpyGobo2MediumReducerSvg = &fyne.StaticResource{
	StaticName: "sharpy_gobo_2_medium_reducer.svg",
	StaticContent: []byte(`<svg xmlns="http://w3.org" viewBox="0 0 100 100" width="100" height="100">
  <circle cx="50" cy="50" r="48" fill="#050507" stroke="#2b2b36" stroke-width="2"/>
  <circle cx="50" cy="50" r="22" fill="#ffffff"/>
</svg>`),
}

var resourceSharpyGobo3SmallReducerSvg = &fyne.StaticResource{
	StaticName: "sharpy_gobo_3_small_reducer.svg",
	StaticContent: []byte(`<svg xmlns="http://w3.org" viewBox="0 0 100 100" width="100" height="100">
  <circle cx="50" cy="50" r="48" fill="#050507" stroke="#2b2b36" stroke-width="2"/>
  <circle cx="50" cy="50" r="13" fill="#ffffff"/>
</svg>`),
}

var resourceSharpyGobo4MicroPinpointSvg = &fyne.StaticResource{
	StaticName: "sharpy_gobo_4_micro_pinpoint.svg",
	StaticContent: []byte(`<svg xmlns="http://w3.org" viewBox="0 0 100 100" width="100" height="100">
  <circle cx="50" cy="50" r="48" fill="#050507" stroke="#2b2b36" stroke-width="2"/>
  <circle cx="50" cy="50" r="6" fill="#ffffff"/>
</svg>`),
}

var resourceSharpyGobo5DotRingSvg = &fyne.StaticResource{
	StaticName: "sharpy_gobo_5_dot_ring.svg",
	StaticContent: []byte(`<svg xmlns="http://w3.org" viewBox="0 0 100 100" width="100" height="100">
  <circle cx="50" cy="50" r="48" fill="#050507" stroke="#2b2b36" stroke-width="2"/>
  <circle cx="50" cy="22" r="4.8" fill="#ffffff"/>
  <circle cx="69.8" cy="30.2" r="4.8" fill="#ffffff"/>
  <circle cx="78" cy="50" r="4.8" fill="#ffffff"/>
  <circle cx="69.8" cy="69.8" r="4.8" fill="#ffffff"/>
  <circle cx="50" cy="78" r="4.8" fill="#ffffff"/>
  <circle cx="30.2" cy="69.8" r="4.8" fill="#ffffff"/>
  <circle cx="22" cy="50" r="4.8" fill="#ffffff"/>
  <circle cx="30.2" cy="30.2" r="4.8" fill="#ffffff"/>
</svg>`),
}

var resourceSharpyGobo6ConcentricRingsSvg = &fyne.StaticResource{
	StaticName: "sharpy_gobo_6_concentric_rings.svg",
	StaticContent: []byte(`<svg xmlns="http://w3.org" viewBox="0 0 100 100" width="100" height="100">
  <circle cx="50" cy="50" r="48" fill="#050507" stroke="#2b2b36" stroke-width="2"/>
  <circle cx="50" cy="50" r="32" fill="none" stroke="#ffffff" stroke-width="5.5"/>
  <circle cx="50" cy="50" r="18" fill="none" stroke="#ffffff" stroke-width="5.5"/>
  <circle cx="50" cy="50" r="5.5" fill="#ffffff"/>
</svg>`),
}

var resourceSharpyGobo7FourDotSquareSvg = &fyne.StaticResource{
	StaticName: "sharpy_gobo_7_four_dot_square.svg",
	StaticContent: []byte(`<svg xmlns="http://w3.org" viewBox="0 0 100 100" width="100" height="100">
  <circle cx="50" cy="50" r="48" fill="#050507" stroke="#2b2b36" stroke-width="2"/>
  <circle cx="34" cy="34" r="7" fill="#ffffff"/>
  <circle cx="66" cy="34" r="7" fill="#ffffff"/>
  <circle cx="34" cy="66" r="7" fill="#ffffff"/>
  <circle cx="66" cy="66" r="7" fill="#ffffff"/>
</svg>`),
}

var resourceSharpyGobo8TriangleDotsSvg = &fyne.StaticResource{
	StaticName: "sharpy_gobo_8_triangle_dots.svg",
	StaticContent: []byte(`<svg xmlns="http://w3.org" viewBox="0 0 100 100" width="100" height="100">
  <circle cx="50" cy="50" r="48" fill="#050507" stroke="#2b2b36" stroke-width="2"/>
  <circle cx="50" cy="26" r="7" fill="#ffffff"/>
  <circle cx="29" cy="63" r="7" fill="#ffffff"/>
  <circle cx="71" cy="63" r="7" fill="#ffffff"/>
</svg>`),
}

var resourceSharpyGobo9StarburstSvg = &fyne.StaticResource{
	StaticName: "sharpy_gobo_9_starburst.svg",
	StaticContent: []byte(`<svg xmlns="http://w3.org" viewBox="0 0 100 100" width="100" height="100">
  <circle cx="50" cy="50" r="48" fill="#050507" stroke="#2b2b36" stroke-width="2"/>
  <polygon points="50,14 56,40 82,34 61,50 82,66 56,60 50,86 44,60 18,66 39,50 18,34 44,40" fill="#ffffff"/>
</svg>`),
}

var resourceSharpyGobo10SlashBarsSvg = &fyne.StaticResource{
	StaticName: "sharpy_gobo_10_slash_bars.svg",
	StaticContent: []byte(`<svg xmlns="http://w3.org" viewBox="0 0 100 100" width="100" height="100">
  <circle cx="50" cy="50" r="48" fill="#050507" stroke="#2b2b36" stroke-width="2"/>
  <g transform="rotate(-35 50 50)">
    <rect x="24" y="28" width="52" height="7" rx="3.5" fill="#ffffff"/>
    <rect x="20" y="46.5" width="60" height="7" rx="3.5" fill="#ffffff"/>
    <rect x="24" y="65" width="52" height="7" rx="3.5" fill="#ffffff"/>
  </g>
</svg>`),
}

var resourceSharpyGobo11TurbineBladesSvg = &fyne.StaticResource{
	StaticName: "sharpy_gobo_11_turbine_blades.svg",
	StaticContent: []byte(`<svg xmlns="http://w3.org" viewBox="0 0 100 100" width="100" height="100">
  <circle cx="50" cy="50" r="48" fill="#050507" stroke="#2b2b36" stroke-width="2"/>
  <g fill="#ffffff">
    <path d="M50,50 L44,18 C53,17 60,21 61,29 Z"/>
    <path d="M50,50 L77,33 C83,41 81,49 75,53 Z"/>
    <path d="M50,50 L72,74 C66,81 58,83 52,77 Z"/>
    <path d="M50,50 L28,74 C20,67 20,59 26,53 Z"/>
    <path d="M50,50 L23,33 C28,25 36,21 42,26 Z"/>
  </g>
  <circle cx="50" cy="50" r="6.5" fill="#050507"/>
</svg>`),
}

var resourceSharpyGobo12MultiDotClusterSvg = &fyne.StaticResource{
	StaticName: "sharpy_gobo_12_multi_dot_cluster.svg",
	StaticContent: []byte(`<svg xmlns="http://w3.org" viewBox="0 0 100 100" width="100" height="100">
  <circle cx="50" cy="50" r="48" fill="#050507" stroke="#2b2b36" stroke-width="2"/>
  <circle cx="50" cy="50" r="5.5" fill="#ffffff"/>
  <circle cx="50" cy="28" r="4.8" fill="#ffffff"/>
  <circle cx="69" cy="39" r="4.8" fill="#ffffff"/>
  <circle cx="69" cy="61" r="4.8" fill="#ffffff"/>
  <circle cx="50" cy="72" r="4.8" fill="#ffffff"/>
  <circle cx="31" cy="61" r="4.8" fill="#ffffff"/>
  <circle cx="31" cy="39" r="4.8" fill="#ffffff"/>
  <circle cx="39" cy="20" r="3.2" fill="#ffffff"/>
  <circle cx="61" cy="20" r="3.2" fill="#ffffff"/>
  <circle cx="80" cy="50" r="3.2" fill="#ffffff"/>
  <circle cx="61" cy="80" r="3.2" fill="#ffffff"/>
  <circle cx="39" cy="80" r="3.2" fill="#ffffff"/>
  <circle cx="20" cy="50" r="3.2" fill="#ffffff"/>
</svg>`),
}
var resourceGoboTunnelSvg = &fyne.StaticResource{
	StaticName: "gobo_tunnel.svg",
	StaticContent: []byte(`<svg xmlns="http://w3.org" viewBox="0 0 100 100" width="100" height="100">
  <circle cx="50" cy="50" r="48" fill="#050507" stroke="#2b2b36" stroke-width="2"/>
  <circle cx="50" cy="50" r="33" fill="none" stroke="#ffffff" stroke-width="4.5"/>
  <circle cx="50" cy="50" r="22" fill="none" stroke="#ffffff" stroke-width="4.5"/>
  <circle cx="50" cy="50" r="11" fill="none" stroke="#ffffff" stroke-width="4.5"/>
</svg>`),
}

var resourceGoboFanBladesSvg = &fyne.StaticResource{
	StaticName: "gobo_fan_blades.svg",
	StaticContent: []byte(`<svg xmlns="http://w3.org" viewBox="0 0 100 100" width="100" height="100">
  <circle cx="50" cy="50" r="48" fill="#050507" stroke="#2b2b36" stroke-width="2"/>
  <g fill="#ffffff">
    <path d="M50,50 L39,17 A34,34 0 0,1 61,17 Z"/>
    <path d="M50,50 L78,33 A34,34 0 0,1 81,55 Z"/>
    <path d="M50,50 L70,77 A34,34 0 0,1 50,84 Z"/>
    <path d="M50,50 L30,77 A34,34 0 0,1 19,55 Z"/>
    <path d="M50,50 L22,33 A34,34 0 0,1 39,17 Z"/>
  </g>
</svg>`),
}

var resourceGoboStarCircleSvg = &fyne.StaticResource{
	StaticName: "gobo_star_circle.svg",
	StaticContent: []byte(`<svg xmlns="http://w3.org" viewBox="0 0 100 100" width="100" height="100">
  <circle cx="50" cy="50" r="48" fill="#050507" stroke="#2b2b36" stroke-width="2"/>
  <circle cx="50" cy="22" r="4.8" fill="#ffffff"/>
  <circle cx="69.8" cy="30.2" r="4.8" fill="#ffffff"/>
  <circle cx="78" cy="50" r="4.8" fill="#ffffff"/>
  <circle cx="69.8" cy="69.8" r="4.8" fill="#ffffff"/>
  <circle cx="50" cy="78" r="4.8" fill="#ffffff"/>
  <circle cx="30.2" cy="69.8" r="4.8" fill="#ffffff"/>
  <circle cx="22" cy="50" r="4.8" fill="#ffffff"/>
  <circle cx="30.2" cy="30.2" r="4.8" fill="#ffffff"/>
  <circle cx="50" cy="50" r="6.5" fill="#ffffff"/>
</svg>`),
}

var resourceGoboTriangleHolesSvg = &fyne.StaticResource{
	StaticName: "gobo_triangle_holes.svg",
	StaticContent: []byte(`<svg xmlns="http://w3.org" viewBox="0 0 100 100" width="100" height="100">
  <circle cx="50" cy="50" r="48" fill="#050507" stroke="#2b2b36" stroke-width="2"/>
  <polygon points="50,22 42,38 58,38" fill="#ffffff"/>
  <polygon points="27,64 41,55 34,70" fill="#ffffff"/>
  <polygon points="73,64 59,55 66,70" fill="#ffffff"/>
</svg>`),
}

var resourceGoboBrokenRingSvg = &fyne.StaticResource{
	StaticName: "gobo_broken_ring.svg",
	StaticContent: []byte(`<svg xmlns="http://w3.org" viewBox="0 0 100 100" width="100" height="100">
  <circle cx="50" cy="50" r="48" fill="#050507" stroke="#2b2b36" stroke-width="2"/>
  <circle cx="50" cy="50" r="28" fill="none" stroke="#ffffff" stroke-width="6" stroke-dasharray="22 12"/>
</svg>`),
}

var resourceGoboSpiralSvg = &fyne.StaticResource{
	StaticName: "gobo_spiral.svg",
	StaticContent: []byte(`<svg xmlns="http://w3.org" viewBox="0 0 100 100" width="100" height="100">
  <circle cx="50" cy="50" r="48" fill="#050507" stroke="#2b2b36" stroke-width="2"/>
  <path d="M50,50 C53,45 59,48 58,55 C55,62 44,62 39,55 C33,44 41,30 53,28 C69,27 78,41 75,56 C72,73 55,83 38,77" fill="none" stroke="#ffffff" stroke-width="5.5" stroke-linecap="round"/>
</svg>`),
}

var resourceGoboCrossBarsSvg = &fyne.StaticResource{
	StaticName: "gobo_cross_bars.svg",
	StaticContent: []byte(`<svg xmlns="http://w3.org" viewBox="0 0 100 100" width="100" height="100">
  <circle cx="50" cy="50" r="48" fill="#050507" stroke="#2b2b36" stroke-width="2"/>
  <rect x="45" y="18" width="10" height="64" rx="3" fill="#ffffff"/>
  <rect x="18" y="45" width="64" height="10" rx="3" fill="#ffffff"/>
</svg>`),
}

var resourceGoboSunburstSvg = &fyne.StaticResource{
	StaticName: "gobo_sunburst.svg",
	StaticContent: []byte(`<svg xmlns="http://w3.org" viewBox="0 0 100 100" width="100" height="100">
  <circle cx="50" cy="50" r="48" fill="#050507" stroke="#2b2b36" stroke-width="2"/>
  <polygon points="50,15 55,39 75,25 61,45 85,50 61,55 75,75 55,61 50,85 45,61 25,75 39,55 15,50 39,45 25,25 45,39" fill="#ffffff"/>
</svg>`),
}

var resourceGoboWebMazeSvg = &fyne.StaticResource{
	StaticName: "gobo_web_maze.svg",
	StaticContent: []byte(`<svg xmlns="http://w3.org" viewBox="0 0 100 100" width="100" height="100">
  <circle cx="50" cy="50" r="48" fill="#050507" stroke="#2b2b36" stroke-width="2"/>
  <polygon points="50,18 77,34 77,66 50,82 23,66 23,34" fill="none" stroke="#ffffff" stroke-width="4.5"/>
  <polygon points="50,33 64,41.5 64,58.5 50,67 36,58.5 36,41.5" fill="none" stroke="#ffffff" stroke-width="4"/>
</svg>`),
}

var resourceGoboShatterShardsSvg = &fyne.StaticResource{
	StaticName: "gobo_shatter_shards.svg",
	StaticContent: []byte(`<svg xmlns="http://w3.org" viewBox="0 0 100 100" width="100" height="100">
  <circle cx="50" cy="50" r="48" fill="#050507" stroke="#2b2b36" stroke-width="2"/>
  <polygon points="31,25 50,34 39,48" fill="#ffffff"/>
  <polygon points="59,22 75,39 56,44" fill="#ffffff"/>
  <polygon points="23,56 44,56 34,75" fill="#ffffff"/>
  <polygon points="55,55 77,59 64,78" fill="#ffffff"/>
</svg>`),
}

var resourceGoboWaveRibbonsSvg = &fyne.StaticResource{
	StaticName: "gobo_wave_ribbons.svg",
	StaticContent: []byte(`<svg xmlns="http://w3.org" viewBox="0 0 100 100" width="100" height="100">
  <circle cx="50" cy="50" r="48" fill="#050507" stroke="#2b2b36" stroke-width="2"/>
  <path d="M22,34 Q36,22 50,34 T78,34" fill="none" stroke="#ffffff" stroke-width="5.5" stroke-linecap="round"/>
  <path d="M22,50 Q36,38 50,50 T78,50" fill="none" stroke="#ffffff" stroke-width="5.5" stroke-linecap="round"/>
  <path d="M22,66 Q36,54 50,66 T78,66" fill="none" stroke="#ffffff" stroke-width="5.5" stroke-linecap="round"/>
</svg>`),
}

// ADJ Inno Pocket Spot — Gobo 1 (DMX 008-015): Segmented Broken Ring
var resourceInnoPocketGobo1BrokenRingSvg = &fyne.StaticResource{
	StaticName: "innopocket_gobo_1_broken_ring.svg",
	StaticContent: []byte(`<svg xmlns="http://w3.org" viewBox="0 0 100 100" width="100" height="100">
  <circle cx="50" cy="50" r="48" fill="#050507" stroke="#2b2b36" stroke-width="2"/>
  <circle cx="50" cy="50" r="30" fill="none" stroke="#ffffff" stroke-width="7.5" stroke-dasharray="36 11" transform="rotate(-18 50 50)"/>
</svg>`),
}

// ADJ Inno Pocket Spot — Gobo 2 (DMX 016-023): Multi-Bar / Parallel Diagonal Stripes
var resourceInnoPocketGobo2ParallelBarsSvg = &fyne.StaticResource{
	StaticName: "innopocket_gobo_2_parallel_bars.svg",
	StaticContent: []byte(`<svg xmlns="http://w3.org" viewBox="0 0 100 100" width="100" height="100">
  <defs><clipPath id="ip2"><circle cx="50" cy="50" r="35"/></clipPath></defs>
  <circle cx="50" cy="50" r="48" fill="#050507" stroke="#2b2b36" stroke-width="2"/>
  <g clip-path="url(#ip2)" transform="rotate(32 50 50)" fill="#ffffff">
    <rect x="12" y="21" width="76" height="6.5" rx="3"/>
    <rect x="12" y="34" width="76" height="7" rx="3"/>
    <rect x="12" y="47" width="76" height="7" rx="3"/>
    <rect x="12" y="60" width="76" height="7" rx="3"/>
    <rect x="12" y="73" width="76" height="6.5" rx="3"/>
  </g>
</svg>`),
}

// ADJ Inno Pocket Spot — Gobo 3 (DMX 024-031): Tri-Beam / 3-Segment Cluster
var resourceInnoPocketGobo3TriDotsSvg = &fyne.StaticResource{
	StaticName: "innopocket_gobo_3_tri_dots.svg",
	StaticContent: []byte(`<svg xmlns="http://w3.org" viewBox="0 0 100 100" width="100" height="100">
  <circle cx="50" cy="50" r="48" fill="#050507" stroke="#2b2b36" stroke-width="2"/>
  <circle cx="50" cy="27" r="10.5" fill="#ffffff"/>
  <circle cx="30" cy="62" r="10.5" fill="#ffffff"/>
  <circle cx="70" cy="62" r="10.5" fill="#ffffff"/>
</svg>`),
}

// ADJ Inno Pocket Spot — Gobo 4 (DMX 032-039): Spiral / 3-Blade Swirl Pinwheel
var resourceInnoPocketGobo4PinwheelSvg = &fyne.StaticResource{
	StaticName: "innopocket_gobo_4_pinwheel.svg",
	StaticContent: []byte(`<svg xmlns="http://w3.org" viewBox="0 0 100 100" width="100" height="100">
  <circle cx="50" cy="50" r="48" fill="#050507" stroke="#2b2b36" stroke-width="2"/>
  <g fill="#ffffff">
    <path d="M50,43 C53,27 66,18 79,23 C73,36 63,43 50,43 Z"/>
    <path d="M56,54 C71,59 77,73 69,84 C59,76 55,65 56,54 Z"/>
    <path d="M44,54 C35,67 21,69 14,58 C25,51 35,51 44,54 Z"/>
  </g>
</svg>`),
}

// ADJ Inno Pocket Spot — Gobo 5 (DMX 040-047): Starburst / Radial Dotted Spokes
var resourceInnoPocketGobo5StarburstSvg = &fyne.StaticResource{
	StaticName: "innopocket_gobo_5_starburst.svg",
	StaticContent: []byte(`<svg xmlns="http://w3.org" viewBox="0 0 100 100" width="100" height="100">
  <circle cx="50" cy="50" r="48" fill="#050507" stroke="#2b2b36" stroke-width="2"/>
  <circle cx="50" cy="50" r="5" fill="none" stroke="#ffffff" stroke-width="2.5"/>
  <g fill="#ffffff">
    <!-- 8 radial spokes of 3 dots each -->
    <circle cx="50" cy="36" r="2.8"/><circle cx="50" cy="27" r="2.8"/><circle cx="50" cy="18" r="2.8"/>
    <circle cx="60" cy="40" r="2.8"/><circle cx="66" cy="34" r="2.8"/><circle cx="73" cy="27" r="2.8"/>
    <circle cx="64" cy="50" r="2.8"/><circle cx="73" cy="50" r="2.8"/><circle cx="82" cy="50" r="2.8"/>
    <circle cx="60" cy="60" r="2.8"/><circle cx="66" cy="66" r="2.8"/><circle cx="73" cy="73" r="2.8"/>
    <circle cx="50" cy="64" r="2.8"/><circle cx="50" cy="73" r="2.8"/><circle cx="50" cy="82" r="2.8"/>
    <circle cx="40" cy="60" r="2.8"/><circle cx="34" cy="66" r="2.8"/><circle cx="27" cy="73" r="2.8"/>
    <circle cx="36" cy="50" r="2.8"/><circle cx="27" cy="50" r="2.8"/><circle cx="18" cy="50" r="2.8"/>
    <circle cx="40" cy="40" r="2.8"/><circle cx="34" cy="34" r="2.8"/><circle cx="27" cy="27" r="2.8"/>
  </g>
</svg>`),
}

// ADJ Inno Pocket Spot — Gobo 6 (DMX 048-055): Abstract Square / Pixel Breakup
var resourceInnoPocketGobo6PixelBreakupSvg = &fyne.StaticResource{
	StaticName: "innopocket_gobo_6_pixel_breakup.svg",
	StaticContent: []byte(`<svg xmlns="http://w3.org" viewBox="0 0 100 100" width="100" height="100">
  <circle cx="50" cy="50" r="48" fill="#050507" stroke="#2b2b36" stroke-width="2"/>
  <g fill="#ffffff">
    <rect x="33" y="22" width="10" height="10" rx="1.5"/>
    <rect x="54" y="24" width="12" height="9" rx="1.5"/>
    <rect x="24" y="37" width="13" height="10" rx="1.5"/>
    <rect x="43" y="36" width="11" height="11" rx="1.5"/>
    <rect x="60" y="38" width="14" height="10" rx="1.5"/>
    <rect x="28" y="52" width="11" height="12" rx="1.5"/>
    <rect x="45" y="53" width="14" height="10" rx="1.5"/>
    <rect x="64" y="53" width="10" height="12" rx="1.5"/>
    <rect x="35" y="68" width="12" height="10" rx="1.5"/>
    <rect x="53" y="67" width="11" height="11" rx="1.5"/>
  </g>
</svg>`),
}

// ADJ Inno Pocket Spot — Gobo 7 (DMX 056-063): Random Multi-Size Dot Cluster
var resourceInnoPocketGobo7DotClusterSvg = &fyne.StaticResource{
	StaticName: "innopocket_gobo_7_dot_cluster.svg",
	StaticContent: []byte(`<svg xmlns="http://w3.org" viewBox="0 0 100 100" width="100" height="100">
  <circle cx="50" cy="50" r="48" fill="#050507" stroke="#2b2b36" stroke-width="2"/>
  <g fill="#ffffff">
    <circle cx="48" cy="23" r="4.5"/>
    <circle cx="32" cy="31" r="3.5"/>
    <circle cx="65" cy="30" r="4"/>
    <circle cx="46" cy="40" r="5"/>
    <circle cx="24" cy="48" r="4.5"/>
    <circle cx="62" cy="47" r="3.5"/>
    <circle cx="77" cy="49" r="4.5"/>
    <circle cx="38" cy="57" r="4"/>
    <circle cx="53" cy="62" r="5"/>
    <circle cx="29" cy="70" r="3.5"/>
    <circle cx="69" cy="68" r="4"/>
    <circle cx="47" cy="78" r="4.5"/>
  </g>
</svg>`),
}
