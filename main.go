package main

import (
	"fmt"
	"os"
	"strconv"
	"strings"

	api "github.com/recrsn/wiz-cli/api"
)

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
  discover                  Discover all WiZ lights on the network
  state <ip>                Get current state of a light
  on <ip>                   Turn light on
  off <ip>                  Turn light off
  brightness <ip> <0-100>   Set brightness level
  color <ip> <r> <g> <b>    Set RGB color (0-255 for each)
  temp <ip> <2200-6500>     Set color temperature in Kelvin
  scene <ip> <name>         Set a predefined scene
  scenes                    List all available scenes
  help                      Show this help message

Examples:
  wiz-light-cli discover
  wiz-light-cli on 192.168.1.100
  wiz-light-cli brightness 192.168.1.100 75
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
	if len(os.Args) < 6 {
		fmt.Fprintf(os.Stderr, "Usage: wiz-light-cli color <ip> <r> <g> <b>\n")
		os.Exit(1)
	}

	ip := os.Args[2]
	r, err := strconv.Atoi(os.Args[3])
	if err != nil {
		fmt.Fprintf(os.Stderr, "Invalid red value: %s\n", os.Args[3])
		os.Exit(1)
	}
	g, err := strconv.Atoi(os.Args[4])
	if err != nil {
		fmt.Fprintf(os.Stderr, "Invalid green value: %s\n", os.Args[4])
		os.Exit(1)
	}
	b, err := strconv.Atoi(os.Args[5])
	if err != nil {
		fmt.Fprintf(os.Stderr, "Invalid blue value: %s\n", os.Args[5])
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
