package main

import (
	"fmt"
	"math"
	"os"
	"sort"
	"strconv"
	"strings"

	api "github.com/recrsn/wiz-cli/api"
)

// HTMLColors maps HTML color names to RGB values
var HTMLColors = map[string][3]int{
	"aliceblue":            {240, 248, 255},
	"antiquewhite":         {250, 235, 215},
	"aqua":                 {0, 255, 255},
	"aquamarine":           {127, 255, 212},
	"azure":                {240, 255, 255},
	"beige":                {245, 245, 220},
	"bisque":               {255, 228, 196},
	"black":                {0, 0, 0},
	"blanchedalmond":       {255, 235, 205},
	"blue":                 {0, 0, 255},
	"blueviolet":           {138, 43, 226},
	"brown":                {165, 42, 42},
	"burlywood":            {222, 184, 135},
	"cadetblue":            {95, 158, 160},
	"chartreuse":           {127, 255, 0},
	"chocolate":            {210, 105, 30},
	"coral":                {255, 127, 80},
	"cornflowerblue":       {100, 149, 237},
	"cornsilk":             {255, 248, 220},
	"crimson":              {220, 20, 60},
	"cyan":                 {0, 255, 255},
	"darkblue":             {0, 0, 139},
	"darkcyan":             {0, 139, 139},
	"darkgoldenrod":        {184, 134, 11},
	"darkgray":             {169, 169, 169},
	"darkgrey":             {169, 169, 169},
	"darkgreen":            {0, 100, 0},
	"darkkhaki":            {189, 183, 107},
	"darkmagenta":          {139, 0, 139},
	"darkolivegreen":       {85, 107, 47},
	"darkorange":           {255, 140, 0},
	"darkorchid":           {153, 50, 204},
	"darkred":              {139, 0, 0},
	"darksalmon":           {233, 150, 122},
	"darkseagreen":         {143, 188, 143},
	"darkslateblue":        {72, 61, 139},
	"darkslategray":        {47, 79, 79},
	"darkslategrey":        {47, 79, 79},
	"darkturquoise":        {0, 206, 209},
	"darkviolet":           {148, 0, 211},
	"deeppink":             {255, 20, 147},
	"deepskyblue":          {0, 191, 255},
	"dimgray":              {105, 105, 105},
	"dimgrey":              {105, 105, 105},
	"dodgerblue":           {30, 144, 255},
	"firebrick":            {178, 34, 34},
	"floralwhite":          {255, 250, 240},
	"forestgreen":          {34, 139, 34},
	"fuchsia":              {255, 0, 255},
	"gainsboro":            {220, 220, 220},
	"ghostwhite":           {248, 248, 255},
	"gold":                 {255, 215, 0},
	"goldenrod":            {218, 165, 32},
	"gray":                 {128, 128, 128},
	"grey":                 {128, 128, 128},
	"green":                {0, 128, 0},
	"greenyellow":          {173, 255, 47},
	"honeydew":             {240, 255, 240},
	"hotpink":              {255, 105, 180},
	"indianred":            {205, 92, 92},
	"indigo":               {75, 0, 130},
	"ivory":                {255, 255, 240},
	"khaki":                {240, 230, 140},
	"lavender":             {230, 230, 250},
	"lavenderblush":        {255, 240, 245},
	"lawngreen":            {124, 252, 0},
	"lemonchiffon":         {255, 250, 205},
	"lightblue":            {173, 216, 230},
	"lightcoral":           {240, 128, 128},
	"lightcyan":            {224, 255, 255},
	"lightgoldenrodyellow": {250, 250, 210},
	"lightgray":            {211, 211, 211},
	"lightgrey":            {211, 211, 211},
	"lightgreen":           {144, 238, 144},
	"lightpink":            {255, 182, 193},
	"lightsalmon":          {255, 160, 122},
	"lightseagreen":        {32, 178, 170},
	"lightskyblue":         {135, 206, 250},
	"lightslategray":       {119, 136, 153},
	"lightslategrey":       {119, 136, 153},
	"lightsteelblue":       {176, 196, 222},
	"lightyellow":          {255, 255, 224},
	"lime":                 {0, 255, 0},
	"limegreen":            {50, 205, 50},
	"linen":                {250, 240, 230},
	"magenta":              {255, 0, 255},
	"maroon":               {128, 0, 0},
	"mediumaquamarine":     {102, 205, 170},
	"mediumblue":           {0, 0, 205},
	"mediumorchid":         {186, 85, 211},
	"mediumpurple":         {147, 112, 219},
	"mediumseagreen":       {60, 179, 113},
	"mediumslateblue":      {123, 104, 238},
	"mediumspringgreen":    {0, 250, 154},
	"mediumturquoise":      {72, 209, 204},
	"mediumvioletred":      {199, 21, 133},
	"midnightblue":         {25, 25, 112},
	"mintcream":            {245, 255, 250},
	"mistyrose":            {255, 228, 225},
	"moccasin":             {255, 228, 181},
	"navajowhite":          {255, 222, 173},
	"navy":                 {0, 0, 128},
	"oldlace":              {253, 245, 230},
	"olive":                {128, 128, 0},
	"olivedrab":            {107, 142, 35},
	"orange":               {255, 165, 0},
	"orangered":            {255, 69, 0},
	"orchid":               {218, 112, 214},
	"palegoldenrod":        {238, 232, 170},
	"palegreen":            {152, 251, 152},
	"paleturquoise":        {175, 238, 238},
	"palevioletred":        {219, 112, 147},
	"papayawhip":           {255, 239, 213},
	"peachpuff":            {255, 218, 185},
	"peru":                 {205, 133, 63},
	"pink":                 {255, 192, 203},
	"plum":                 {221, 160, 221},
	"powderblue":           {176, 224, 230},
	"purple":               {128, 0, 128},
	"rebeccapurple":        {102, 51, 153},
	"red":                  {255, 0, 0},
	"rosybrown":            {188, 143, 143},
	"royalblue":            {65, 105, 225},
	"saddlebrown":          {139, 69, 19},
	"salmon":               {250, 128, 114},
	"sandybrown":           {244, 164, 96},
	"seagreen":             {46, 139, 87},
	"seashell":             {255, 245, 238},
	"sienna":               {160, 82, 45},
	"silver":               {192, 192, 192},
	"skyblue":              {135, 206, 235},
	"slateblue":            {106, 90, 205},
	"slategray":            {112, 128, 144},
	"slategrey":            {112, 128, 144},
	"snow":                 {255, 250, 250},
	"springgreen":          {0, 255, 127},
	"steelblue":            {70, 130, 180},
	"tan":                  {210, 180, 140},
	"teal":                 {0, 128, 128},
	"thistle":              {216, 191, 216},
	"tomato":               {255, 99, 71},
	"turquoise":            {64, 224, 208},
	"violet":               {238, 130, 238},
	"wheat":                {245, 222, 179},
	"white":                {255, 255, 255},
	"whitesmoke":           {245, 245, 245},
	"yellow":               {255, 255, 0},
	"yellowgreen":          {154, 205, 50},
}

// ColorTemperatureAliases maps common names to color temperature values in Kelvin
var ColorTemperatureAliases = map[string]int{
	"candle":       2200,
	"warm":         2700,
	"warmwhite":    2700,
	"incandescent": 2700,
	"tungsten":     3000,
	"soft":         3000,
	"softwhite":    3000,
	"sunrise":      3500,
	"sunset":       3500,
	"neutral":      4000,
	"cool":         5000,
	"coolwhite":    5000,
	"daylight":     5500,
	"cloudy":       6000,
	"overcast":     6500,
	"shade":        6500,
}

func main() {
	if len(os.Args) < 2 {
		printUsage()
		os.Exit(1)
	}

	command := os.Args[1]

	switch command {
	case "discover":
		handleDiscover()
	case "state":
		handleState()
	case "on":
		handleOn()
	case "off":
		handleOff()
	case "brightness":
		handleBrightness()
	case "color":
		handleColor()
	case "colors":
		handleListColors()
	case "temp":
		handleColorTemp()
	case "temps":
		handleListTemps()
	case "scene":
		handleScene()
	case "scenes":
		handleListScenes()
	case "help", "--help", "-h":
		printUsage()
	default:
		fmt.Fprintf(os.Stderr, "Unknown command: %s\n\n", command)
		printUsage()
		os.Exit(1)
	}
}

func printUsage() {
	fmt.Println(`WiZ Light CLI - Control WiZ lights from command line

Usage:
  wiz-cli <command> [arguments]

Commands:
  discover [--debug]            Discover all WiZ lights on the network
  state <ip>                    Get current state of a light
  on <ip>                       Turn light on
  off <ip>                      Turn light off
  brightness <ip> <0-100>       Set brightness level
  color <ip> <color_name>       Set color by HTML name (e.g. red, blue, hotpink)
  color <ip> <r> <g> <b>        Set RGB color (0-255 for each)
  colors                        List all available color names
  temp <ip> <alias_name>        Set color temperature by alias (e.g. warm, cool, daylight)
  temp <ip> <2200-6500>         Set color temperature in Kelvin
  temps                         List all available temperature aliases
  scene <ip> <name>             Set a predefined scene
  scenes                        List all available scenes
  help                          Show this help message

All commands support --help or -h for detailed usage information.

Examples:
  wiz-cli discover
  wiz-cli discover --debug
  wiz-cli on 192.168.1.100
  wiz-cli brightness 192.168.1.100 75
  wiz-cli color 192.168.1.100 red
  wiz-cli color 192.168.1.100 255 0 0
  wiz-cli temp 192.168.1.100 warm
  wiz-cli temp 192.168.1.100 4000
  wiz-cli scene 192.168.1.100 ocean`)
}

func hasHelpFlag() bool {
	for _, arg := range os.Args {
		if arg == "--help" || arg == "-h" {
			return true
		}
	}
	return false
}

func handleDiscover() {
	if hasHelpFlag() {
		fmt.Println(`Discover WiZ lights on the network

Usage:
  wiz-cli discover [--debug]

Options:
  --debug    Show detailed discovery information
  --help     Show this help message`)
		return
	}

	debug := false
	for _, arg := range os.Args[2:] {
		if arg == "--debug" {
			debug = true
		}
	}

	if debug {
		fmt.Println("Discovering WiZ lights (debug mode)...")
		fmt.Println()
	} else {
		fmt.Println("Discovering WiZ lights...")
	}

	lights, err := api.DiscoverWithDebug(debug)
	if err != nil {
		if debug {
			fmt.Fprintf(os.Stderr, "\nError discovering lights: %v\n", err)
		} else {
			fmt.Fprintf(os.Stderr, "Error discovering lights: %v\n", err)
		}
		os.Exit(1)
	}

	if debug {
		fmt.Println()
	}

	if len(lights) == 0 {
		fmt.Println("No lights found")
		return
	}

	fmt.Printf("\nFound %d light(s):\n\n", len(lights))
	for i, light := range lights {
		fmt.Printf("%d. IP: %s, MAC: %s\n", i+1, light.IP, light.MAC)
	}
}

func handleState() {
	if hasHelpFlag() || len(os.Args) < 3 {
		fmt.Println(`Get current state of a WiZ light

Usage:
  wiz-cli state <ip>

Arguments:
  ip    IP address of the light

Examples:
  wiz-cli state 192.168.1.100`)
		if !hasHelpFlag() {
			os.Exit(1)
		}
		return
	}

	ip := os.Args[2]
	light, err := api.GetState(ip)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error getting state: %v\n", err)
		os.Exit(1)
	}

	fmt.Printf("Light: %s (MAC: %s)\n", light.IP, light.MAC)
	fmt.Printf("State: %s\n", boolToOnOff(light.State))
	fmt.Printf("RSSI: %d dBm\n", light.RSSI)
	fmt.Printf("Brightness: %d%%\n", light.Dimming)

	if light.R > 0 || light.G > 0 || light.B > 0 {
		fmt.Printf("RGB Color: (%d, %d, %d)\n", light.R, light.G, light.B)
	}
	if light.Temp > 0 {
		fmt.Printf("Color Temp: %dK\n", light.Temp)
	}
	if light.SceneID > 0 {
		fmt.Printf("Scene ID: %d\n", light.SceneID)
	}
}

func handleOn() {
	if hasHelpFlag() || len(os.Args) < 3 {
		fmt.Println(`Turn a WiZ light on

Usage:
  wiz-cli on <ip>

Arguments:
  ip    IP address of the light

Examples:
  wiz-cli on 192.168.1.100`)
		if !hasHelpFlag() {
			os.Exit(1)
		}
		return
	}

	ip := os.Args[2]
	if err := api.SetState(ip, true); err != nil {
		fmt.Fprintf(os.Stderr, "Error turning light on: %v\n", err)
		os.Exit(1)
	}

	fmt.Printf("Light %s turned on\n", ip)
}

func handleOff() {
	if hasHelpFlag() || len(os.Args) < 3 {
		fmt.Println(`Turn a WiZ light off

Usage:
  wiz-cli off <ip>

Arguments:
  ip    IP address of the light

Examples:
  wiz-cli off 192.168.1.100`)
		if !hasHelpFlag() {
			os.Exit(1)
		}
		return
	}

	ip := os.Args[2]
	if err := api.SetState(ip, false); err != nil {
		fmt.Fprintf(os.Stderr, "Error turning light off: %v\n", err)
		os.Exit(1)
	}

	fmt.Printf("Light %s turned off\n", ip)
}

func handleBrightness() {
	if hasHelpFlag() || len(os.Args) < 4 {
		fmt.Println(`Set brightness of a WiZ light

Usage:
  wiz-cli brightness <ip> <level>

Arguments:
  ip       IP address of the light
  level    Brightness level (0-100)

Examples:
  wiz-cli brightness 192.168.1.100 75
  wiz-cli brightness 192.168.1.100 100`)
		if !hasHelpFlag() {
			os.Exit(1)
		}
		return
	}

	ip := os.Args[2]
	brightness, err := strconv.Atoi(os.Args[3])
	if err != nil {
		fmt.Fprintf(os.Stderr, "Invalid brightness value: %s\n", os.Args[3])
		os.Exit(1)
	}

	if err := api.SetBrightness(ip, brightness); err != nil {
		fmt.Fprintf(os.Stderr, "Error setting brightness: %v\n", err)
		os.Exit(1)
	}

	fmt.Printf("Light %s brightness set to %d%%\n", ip, brightness)
}

func handleColor() {
	if hasHelpFlag() || len(os.Args) < 4 {
		fmt.Println(`Set color of a WiZ light

Usage:
  wiz-cli color <ip> <color_name>
  wiz-cli color <ip> <r> <g> <b>

Arguments:
  ip           IP address of the light
  color_name   HTML color name (e.g. red, blue, hotpink)
  r g b        RGB values (0-255 for each)

Examples:
  wiz-cli color 192.168.1.100 red
  wiz-cli color 192.168.1.100 hotpink
  wiz-cli color 192.168.1.100 255 0 0`)
		if !hasHelpFlag() {
			os.Exit(1)
		}
		return
	}

	ip := os.Args[2]

	var r, g, b int
	var err error

	// Check if using color name (single argument) or RGB values (three arguments)
	if len(os.Args) == 4 {
		// Try to parse as color name
		colorName := strings.ToLower(os.Args[3])
		if rgb, ok := HTMLColors[colorName]; ok {
			r, g, b = rgb[0], rgb[1], rgb[2]
		} else {
			fmt.Fprintf(os.Stderr, "Unknown color name: %s\n", colorName)
			fmt.Fprintf(os.Stderr, "Use RGB values (3 numbers) or a valid HTML color name\n")
			os.Exit(1)
		}
	} else if len(os.Args) == 6 {
		// Parse as RGB values
		r, err = strconv.Atoi(os.Args[3])
		if err != nil {
			fmt.Fprintf(os.Stderr, "Invalid red value: %s\n", os.Args[3])
			os.Exit(1)
		}
		g, err = strconv.Atoi(os.Args[4])
		if err != nil {
			fmt.Fprintf(os.Stderr, "Invalid green value: %s\n", os.Args[4])
			os.Exit(1)
		}
		b, err = strconv.Atoi(os.Args[5])
		if err != nil {
			fmt.Fprintf(os.Stderr, "Invalid blue value: %s\n", os.Args[5])
			os.Exit(1)
		}
	} else {
		fmt.Fprintf(os.Stderr, "Usage: wiz-cli color <ip> <color_name> OR <ip> <r> <g> <b>\n")
		os.Exit(1)
	}

	if err := api.SetColor(ip, r, g, b); err != nil {
		fmt.Fprintf(os.Stderr, "Error setting color: %v\n", err)
		os.Exit(1)
	}

	fmt.Printf("Light %s color set to RGB(%d, %d, %d)\n", ip, r, g, b)
}

func handleColorTemp() {
	if hasHelpFlag() || len(os.Args) < 4 {
		fmt.Println(`Set color temperature of a WiZ light

Usage:
  wiz-cli temp <ip> <alias_name>
  wiz-cli temp <ip> <kelvin>

Arguments:
  ip           IP address of the light
  alias_name   Temperature alias (warm, cool, daylight, etc.)
  kelvin       Temperature in Kelvin (2200-6500)

Available aliases:
  candle (2200K), warm/warmwhite (2700K), soft/softwhite (3000K),
  neutral (4000K), cool/coolwhite (5000K), daylight (5500K),
  overcast/shade (6500K)

Examples:
  wiz-cli temp 192.168.1.100 warm
  wiz-cli temp 192.168.1.100 daylight
  wiz-cli temp 192.168.1.100 4000`)
		if !hasHelpFlag() {
			os.Exit(1)
		}
		return
	}

	ip := os.Args[2]
	tempArg := strings.ToLower(os.Args[3])

	var temp int

	// Check if it's an alias first
	if aliasTemp, ok := ColorTemperatureAliases[tempArg]; ok {
		temp = aliasTemp
	} else {
		// Try to parse as numeric value
		var err error
		temp, err = strconv.Atoi(os.Args[3])
		if err != nil {
			fmt.Fprintf(os.Stderr, "Invalid temperature value: %s\n", os.Args[3])
			fmt.Fprintf(os.Stderr, "Use a numeric value (2200-6500) or an alias name\n")
			os.Exit(1)
		}
	}

	if err := api.SetColorTemp(ip, temp); err != nil {
		fmt.Fprintf(os.Stderr, "Error setting color temperature: %v\n", err)
		os.Exit(1)
	}

	fmt.Printf("Light %s color temperature set to %dK\n", ip, temp)
}

func handleScene() {
	if hasHelpFlag() || len(os.Args) < 4 {
		fmt.Println(`Set a predefined scene on a WiZ light

Usage:
  wiz-cli scene <ip> <scene_name>

Arguments:
  ip           IP address of the light
  scene_name   Name of the scene to activate

Run 'wiz-cli scenes' to see all available scenes.

Examples:
  wiz-cli scene 192.168.1.100 ocean
  wiz-cli scene 192.168.1.100 sunset
  wiz-cli scene 192.168.1.100 cozy`)
		if !hasHelpFlag() {
			os.Exit(1)
		}
		return
	}

	ip := os.Args[2]
	sceneName := strings.ToLower(os.Args[3])

	sceneID, ok := api.Scenes[sceneName]
	if !ok {
		fmt.Fprintf(os.Stderr, "Unknown scene: %s\n", sceneName)
		fmt.Fprintf(os.Stderr, "Run 'wiz-cli scenes' to see available scenes\n")
		os.Exit(1)
	}

	if err := api.SetScene(ip, sceneID); err != nil {
		fmt.Fprintf(os.Stderr, "Error setting scene: %v\n", err)
		os.Exit(1)
	}

	fmt.Printf("Light %s scene set to '%s'\n", ip, sceneName)
}

func handleListScenes() {
	if hasHelpFlag() {
		fmt.Println(`List all available WiZ light scenes

Usage:
  wiz-cli scenes

This command displays all predefined scenes that can be activated
using the 'wiz-cli scene' command.`)
		return
	}

	fmt.Println("Available scenes:")
	fmt.Println()

	scenes := []string{
		"ocean", "romance", "sunset", "party", "fireplace", "cozy", "forest",
		"pastel", "wakeup", "bedtime", "warmwhite", "daylight", "coolwhite",
		"nightlight", "focus", "relax", "truecolors", "tvtime", "plant",
		"spring", "summer", "fall", "deepdive", "jungle", "mojito", "club",
		"christmas", "halloween", "candlelight", "goldenwhite", "pulse", "steampunk",
	}

	for _, scene := range scenes {
		fmt.Printf("  - %s\n", scene)
	}
}

func handleListColors() {
	if hasHelpFlag() {
		fmt.Println(`List all available HTML color names

Usage:
  wiz-cli colors

This command displays all HTML color names that can be used
with the 'wiz-cli color' command.`)
		return
	}

	fmt.Printf("Available HTML color names (%d total):\n\n", len(HTMLColors))

	// Get sorted color names
	colors := make([]string, 0, len(HTMLColors))
	for color := range HTMLColors {
		colors = append(colors, color)
	}

	sort.Strings(colors)

	// Print with color squares
	for _, color := range colors {
		rgb := HTMLColors[color]
		// ANSI escape code for RGB background color
		fmt.Printf("  \033[48;2;%d;%d;%dm  \033[0m %s\n", rgb[0], rgb[1], rgb[2], color)
	}
}

func handleListTemps() {
	if hasHelpFlag() {
		fmt.Println(`List all available color temperature aliases

Usage:
  wiz-cli temps

This command displays all temperature aliases that can be used
with the 'wiz-cli temp' command.`)
		return
	}

	fmt.Println("Available temperature aliases:\n")

	// Get unique temperatures with their aliases
	type tempInfo struct {
		temp    int
		aliases []string
	}

	tempMap := make(map[int][]string)
	for alias, temp := range ColorTemperatureAliases {
		tempMap[temp] = append(tempMap[temp], alias)
	}

	// Create sorted list of unique temperatures
	temps := make([]int, 0, len(tempMap))
	for temp := range tempMap {
		temps = append(temps, temp)
	}
	sort.Ints(temps)

	for _, temp := range temps {
		// Convert temperature to RGB approximation
		r, g, b := kelvinToRGB(temp)
		aliases := tempMap[temp]
		sort.Strings(aliases)

		// ANSI escape code for RGB background color
		aliasStr := strings.Join(aliases, ", ")
		fmt.Printf("  \033[48;2;%d;%d;%dm  \033[0m %-40s %dK\n", r, g, b, aliasStr, temp)
	}
}

// kelvinToRGB converts color temperature in Kelvin to approximate RGB values
// Based on Tanner Helland's algorithm
func kelvinToRGB(kelvin int) (int, int, int) {
	temp := float64(kelvin) / 100.0

	var r, g, b float64

	// Calculate red
	if temp <= 66 {
		r = 255
	} else {
		r = temp - 60
		r = 329.698727446 * math.Pow(r, -0.1332047592)
		if r < 0 {
			r = 0
		}
		if r > 255 {
			r = 255
		}
	}

	// Calculate green
	if temp <= 66 {
		g = temp
		g = 99.4708025861*math.Log(g) - 161.1195681661
		if g < 0 {
			g = 0
		}
		if g > 255 {
			g = 255
		}
	} else {
		g = temp - 60
		g = 288.1221695283 * math.Pow(g, -0.0755148492)
		if g < 0 {
			g = 0
		}
		if g > 255 {
			g = 255
		}
	}

	// Calculate blue
	if temp >= 66 {
		b = 255
	} else if temp <= 19 {
		b = 0
	} else {
		b = temp - 10
		b = 138.5177312231*math.Log(b) - 305.0447927307
		if b < 0 {
			b = 0
		}
		if b > 255 {
			b = 255
		}
	}

	return int(r), int(g), int(b)
}

func boolToOnOff(b bool) string {
	if b {
		return "ON"
	}
	return "OFF"
}
