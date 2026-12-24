package icons

import "fyne.io/fyne/v2"

var GoboIconNames = []string{
	"None",
	"Open (White)",
	"Gobo 1 (Yellow Swirl)",
	"Gobo 2 (Red Rose)",
	"Gobo 3 (Green Slash)",
	"Gobo 4 (Blue Burst)",
	"Gobo 5 (RGB Commas)",
	"Gobo 6 (Magenta Dots)",
	"Gobo 7 (Light Blue Mesh)",
	"Gobo 8 (Magenta/Blue Ring)",
}

func GetGoboIcon(name string) fyne.Resource {
	switch name {
	case "Open (White)":
		return resourceComscanGobo0OpenSvg
	case "Gobo 1 (Yellow Swirl)":
		return resourceComscanGobo1YellowSvg
	case "Gobo 2 (Red Rose)":
		return resourceComscanGobo2RedSvg
	case "Gobo 3 (Green Slash)":
		return resourceComscanGobo3GreenSvg
	case "Gobo 4 (Blue Burst)":
		return resourceComscanGobo4BlueSvg
	case "Gobo 5 (RGB Commas)":
		return resourceComscanGobo5RGBSvg
	case "Gobo 6 (Magenta Dots)":
		return resourceComscanGobo6MagentaSvg
	case "Gobo 7 (Light Blue Mesh)":
		return resourceComscanGobo7LightBlueSvg
	case "Gobo 8 (Magenta/Blue Ring)":
		return resourceComscanGobo8SplitRingSvg
	default:
		return nil
	}
}

// Keep the resourceComscanGobo0OpenSvg .. resourceComscanGobo8SplitRingSvg definitions from earlier here.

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
	idx := (dmxVal % 64) / 8
	if int(idx) < len(ComscanGobos) {
		return ComscanGobos[idx].Resource
	}
	return resourceComscanGobo0OpenSvg
}

var resourceComscanGobo0OpenSvg = &fyne.StaticResource{
	StaticName: "comscan_gobo_0_open.svg",
	StaticContent: []byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 100 100" width="100" height="100">
  <circle cx="50" cy="50" r="48" fill="#050507" stroke="#2b2b36" stroke-width="2"/>
  <circle cx="50" cy="50" r="44" fill="#ffffff"/>
</svg>`),
}

var resourceComscanGobo1YellowSvg = &fyne.StaticResource{
	StaticName: "comscan_gobo_1_yellow.svg",
	StaticContent: []byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 100 100" width="100" height="100">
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
	StaticContent: []byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 100 100" width="100" height="100">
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
	StaticContent: []byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 100 100" width="100" height="100">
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
	StaticContent: []byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 100 100" width="100" height="100">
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
	StaticContent: []byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 100 100" width="100" height="100">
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
	StaticContent: []byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 100 100" width="100" height="100">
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
	StaticContent: []byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 100 100" width="100" height="100">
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
	StaticContent: []byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 100 100" width="100" height="100">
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
