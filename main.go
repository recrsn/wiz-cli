package main

import (
	"fmt"
	"os"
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

func main() {
	if len(os.Args) < 2 {
		printUsage()
		os.Exit(1)
	}

	command := os.Args[1]

	switch command {
	case "discover":
		handleDiscover()
	case "discover-debug":
		handleDiscoverDebug()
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
	case "temp":
		handleColorTemp()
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
  wiz-light-cli <command> [arguments]

Commands:
  discover                      Discover all WiZ lights on the network
  state <ip>                    Get current state of a light
  on <ip>                       Turn light on
  off <ip>                      Turn light off
  brightness <ip> <0-100>       Set brightness level
  color <ip> <color_name>       Set color by HTML name (e.g. red, blue, hotpink)
  color <ip> <r> <g> <b>        Set RGB color (0-255 for each)
  temp <ip> <2200-6500>         Set color temperature in Kelvin
  scene <ip> <name>             Set a predefined scene
  scenes                        List all available scenes
  help                          Show this help message

Examples:
  wiz-light-cli discover
  wiz-light-cli on 192.168.1.100
  wiz-light-cli brightness 192.168.1.100 75
  wiz-light-cli color 192.168.1.100 red
  wiz-light-cli color 192.168.1.100 255 0 0
  wiz-light-cli temp 192.168.1.100 4000
  wiz-light-cli scene 192.168.1.100 ocean`)
}

func handleDiscover() {
	fmt.Println("Discovering WiZ lights...")
	lights, err := api.Discover()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error discovering lights: %v\n", err)
		os.Exit(1)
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

func handleDiscoverDebug() {
	fmt.Println("Discovering WiZ lights (debug mode)...")
	fmt.Println()
	lights, err := api.DiscoverWithDebug(true)
	if err != nil {
		fmt.Fprintf(os.Stderr, "\nError discovering lights: %v\n", err)
		os.Exit(1)
	}

	fmt.Println()
	if len(lights) == 0 {
		fmt.Println("No lights found")
		return
	}

	fmt.Printf("Found %d light(s):\n\n", len(lights))
	for i, light := range lights {
		fmt.Printf("%d. IP: %s, MAC: %s\n", i+1, light.IP, light.MAC)
	}
}

func handleState() {
	if len(os.Args) < 3 {
		fmt.Fprintf(os.Stderr, "Usage: wiz-light-cli state <ip>\n")
		os.Exit(1)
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
	if len(os.Args) < 3 {
		fmt.Fprintf(os.Stderr, "Usage: wiz-light-cli on <ip>\n")
		os.Exit(1)
	}

	ip := os.Args[2]
	if err := api.SetState(ip, true); err != nil {
		fmt.Fprintf(os.Stderr, "Error turning light on: %v\n", err)
		os.Exit(1)
	}

	fmt.Printf("Light %s turned on\n", ip)
}

func handleOff() {
	if len(os.Args) < 3 {
		fmt.Fprintf(os.Stderr, "Usage: wiz-light-cli off <ip>\n")
		os.Exit(1)
	}

	ip := os.Args[2]
	if err := api.SetState(ip, false); err != nil {
		fmt.Fprintf(os.Stderr, "Error turning light off: %v\n", err)
		os.Exit(1)
	}

	fmt.Printf("Light %s turned off\n", ip)
}

func handleBrightness() {
	if len(os.Args) < 4 {
		fmt.Fprintf(os.Stderr, "Usage: wiz-light-cli brightness <ip> <0-100>\n")
		os.Exit(1)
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
	if len(os.Args) < 4 {
		fmt.Fprintf(os.Stderr, "Usage: wiz-light-cli color <ip> <color_name> OR <ip> <r> <g> <b>\n")
		os.Exit(1)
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
		fmt.Fprintf(os.Stderr, "Usage: wiz-light-cli color <ip> <color_name> OR <ip> <r> <g> <b>\n")
		os.Exit(1)
	}

	if err := api.SetColor(ip, r, g, b); err != nil {
		fmt.Fprintf(os.Stderr, "Error setting color: %v\n", err)
		os.Exit(1)
	}

	fmt.Printf("Light %s color set to RGB(%d, %d, %d)\n", ip, r, g, b)
}

func handleColorTemp() {
	if len(os.Args) < 4 {
		fmt.Fprintf(os.Stderr, "Usage: wiz-light-cli temp <ip> <2200-6500>\n")
		os.Exit(1)
	}

	ip := os.Args[2]
	temp, err := strconv.Atoi(os.Args[3])
	if err != nil {
		fmt.Fprintf(os.Stderr, "Invalid temperature value: %s\n", os.Args[3])
		os.Exit(1)
	}

	if err := api.SetColorTemp(ip, temp); err != nil {
		fmt.Fprintf(os.Stderr, "Error setting color temperature: %v\n", err)
		os.Exit(1)
	}

	fmt.Printf("Light %s color temperature set to %dK\n", ip, temp)
}

func handleScene() {
	if len(os.Args) < 4 {
		fmt.Fprintf(os.Stderr, "Usage: wiz-light-cli scene <ip> <scene_name>\n")
		fmt.Fprintf(os.Stderr, "Run 'wiz-light-cli scenes' to see available scenes\n")
		os.Exit(1)
	}

	ip := os.Args[2]
	sceneName := strings.ToLower(os.Args[3])

	sceneID, ok := api.Scenes[sceneName]
	if !ok {
		fmt.Fprintf(os.Stderr, "Unknown scene: %s\n", sceneName)
		fmt.Fprintf(os.Stderr, "Run 'wiz-light-cli scenes' to see available scenes\n")
		os.Exit(1)
	}

	if err := api.SetScene(ip, sceneID); err != nil {
		fmt.Fprintf(os.Stderr, "Error setting scene: %v\n", err)
		os.Exit(1)
	}

	fmt.Printf("Light %s scene set to '%s'\n", ip, sceneName)
}

func handleListScenes() {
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

func boolToOnOff(b bool) string {
	if b {
		return "ON"
	}
	return "OFF"
}
