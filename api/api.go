package wiz

import (
	"encoding/json"
	"fmt"
	"net"
	"syscall"
	"time"

	"golang.org/x/sys/unix"
)

const (
	Port         = 38899
	Timeout      = 5 * time.Second
)

// Light represents a WiZ light bulb
type Light struct {
	IP      string
	MAC     string
	State   bool
	RSSI    int
	Dimming int
	R       int
	G       int
	B       int
	C       int
	W       int
	Temp    int
	SceneID int
}

// Request represents a WiZ protocol request
type Request struct {
	Method string                 `json:"method"`
	Params map[string]interface{} `json:"params,omitempty"`
}

// Response represents a WiZ protocol response
type Response struct {
	Method string `json:"method"`
	Env    string `json:"env"`
	Result struct {
		MAC     string `json:"mac"`
		RSSI    int    `json:"rssi"`
		State   bool   `json:"state"`
		SceneID int    `json:"sceneId"`
		R       int    `json:"r"`
		G       int    `json:"g"`
		B       int    `json:"b"`
		C       int    `json:"c"`
		W       int    `json:"w"`
		Dimming int    `json:"dimming"`
		Temp    int    `json:"temp"`
	} `json:"result"`
	Error *struct {
		Code    int    `json:"code"`
		Message string `json:"message"`
	} `json:"error,omitempty"`
}

// RegistrationResponse for discovery
type RegistrationResponse struct {
	Method string `json:"method"`
	Env    string `json:"env"`
	Result struct {
		MAC       string `json:"mac"`
		Success   bool   `json:"success"`
		IP        string `json:"ip"`
		FwVersion string `json:"fwVersion"`
	} `json:"result"`
}

// sendUDP sends a UDP message and returns the response
func sendUDP(ip string, port int, req Request) (*Response, error) {
	addr := fmt.Sprintf("%s:%d", ip, port)
	conn, err := net.DialTimeout("udp", addr, Timeout)
	if err != nil {
		return nil, fmt.Errorf("failed to connect: %w", err)
	}
	defer conn.Close()

	data, err := json.Marshal(req)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal request: %w", err)
	}

	if err := conn.SetDeadline(time.Now().Add(Timeout)); err != nil {
		return nil, fmt.Errorf("failed to set deadline: %w", err)
	}

	if _, err := conn.Write(data); err != nil {
		return nil, fmt.Errorf("failed to send request: %w", err)
	}

	buf := make([]byte, 1024)
	n, err := conn.Read(buf)
	if err != nil {
		return nil, fmt.Errorf("failed to read response: %w", err)
	}

	var resp Response
	if err := json.Unmarshal(buf[:n], &resp); err != nil {
		return nil, fmt.Errorf("failed to unmarshal response: %w", err)
	}

	if resp.Error != nil {
		return nil, fmt.Errorf("WiZ error: %s (code %d)", resp.Error.Message, resp.Error.Code)
	}

	return &resp, nil
}

// DiscoverWithDebug finds all WiZ lights on the network with debug output
func DiscoverWithDebug(debug bool) ([]*Light, error) {
	// Listen on random port with SO_REUSEPORT
	conn, err := net.ListenUDP("udp", &net.UDPAddr{
		IP:   net.IPv4zero,
		Port: 0, // Random port
	})
	if err != nil {
		return nil, fmt.Errorf("failed to listen: %w", err)
	}
	defer conn.Close()

	// Enable SO_REUSEPORT
	rawConn, err := conn.SyscallConn()
	if err != nil {
		return nil, fmt.Errorf("failed to get raw connection: %w", err)
	}

	var sockOptErr error
	err = rawConn.Control(func(fd uintptr) {
		sockOptErr = syscall.SetsockoptInt(int(fd), syscall.SOL_SOCKET, unix.SO_REUSEPORT, 1)
	})
	if err != nil {
		return nil, fmt.Errorf("failed to control connection: %w", err)
	}
	if sockOptErr != nil {
		return nil, fmt.Errorf("failed to set SO_REUSEPORT: %w", sockOptErr)
	}

	req := Request{
		Method: "registration",
		Params: map[string]interface{}{
			"phoneMac": "AAAAAAAAAAAA",
			"register": false,
			"phoneIp":  "1.2.3.4",
			"id":       "1",
		},
	}

	data, err := json.Marshal(req)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal request: %w", err)
	}

	// Try broadcast addresses
	broadcastAddrs := []*net.UDPAddr{
		{IP: net.ParseIP("255.255.255.255"), Port: Port},
	}

	// Get local network broadcast addresses
	ifaces, err := net.Interfaces()
	if err == nil {
		for _, iface := range ifaces {
			if iface.Flags&net.FlagUp == 0 || iface.Flags&net.FlagBroadcast == 0 {
				continue
			}
			addrs, err := iface.Addrs()
			if err != nil {
				continue
			}
			for _, addr := range addrs {
				if ipnet, ok := addr.(*net.IPNet); ok && !ipnet.IP.IsLoopback() {
					if ipnet.IP.To4() != nil {
						// Calculate broadcast address
						broadcast := make(net.IP, 4)
						for i := range broadcast {
							broadcast[i] = ipnet.IP.To4()[i] | ^ipnet.Mask[i]
						}
						broadcastAddrs = append(broadcastAddrs, &net.UDPAddr{
							IP:   broadcast,
							Port: Port,
						})
					}
				}
			}
		}
	}

	// Send to all broadcast addresses
	if debug {
		fmt.Printf("Sending discovery to %d broadcast address(es):\n", len(broadcastAddrs))
	}
	for _, broadcastAddr := range broadcastAddrs {
		if debug {
			fmt.Printf("  - %s:%d\n", broadcastAddr.IP, broadcastAddr.Port)
		}
		conn.WriteToUDP(data, broadcastAddr)
	}

	if err := conn.SetReadDeadline(time.Now().Add(5 * time.Second)); err != nil {
		return nil, fmt.Errorf("failed to set deadline: %w", err)
	}

	lights := make([]*Light, 0)
	seen := make(map[string]bool)
	buf := make([]byte, 1024)

	if debug {
		fmt.Println("\nWaiting for responses...")
	}

	responseCount := 0
	for {
		n, addr, err := conn.ReadFromUDP(buf)
		if err != nil {
			if netErr, ok := err.(net.Error); ok && netErr.Timeout() {
				break
			}
			return nil, fmt.Errorf("failed to read response: %w", err)
		}

		responseCount++
		if debug {
			fmt.Printf("Received response #%d from %s (%d bytes)\n", responseCount, addr.IP, n)
		}

		var resp RegistrationResponse
		if err := json.Unmarshal(buf[:n], &resp); err != nil {
			if debug {
				fmt.Printf("  Failed to parse JSON: %v\n", err)
				fmt.Printf("  Raw data: %s\n", string(buf[:n]))
			}
			continue
		}

		if debug {
			fmt.Printf("  Method: %s, Success: %v, MAC: %s\n", resp.Method, resp.Result.Success, resp.Result.MAC)
		}

		if resp.Method == "registration" && resp.Result.Success {
			ip := addr.IP.String()
			if !seen[ip] {
				seen[ip] = true
				light := &Light{
					IP:  ip,
					MAC: resp.Result.MAC,
				}
				lights = append(lights, light)
				if debug {
					fmt.Printf("  ✓ Added light: %s\n", ip)
				}
			}
		}
	}

	return lights, nil
}

// Discover finds all WiZ lights on the network
func Discover() ([]*Light, error) {
	return DiscoverWithDebug(false)
}

// GetState retrieves the current state of a light
func GetState(ip string) (*Light, error) {
	req := Request{
		Method: "getPilot",
		Params: map[string]interface{}{},
	}

	resp, err := sendUDP(ip, Port, req)
	if err != nil {
		return nil, err
	}

	return &Light{
		IP:      ip,
		MAC:     resp.Result.MAC,
		State:   resp.Result.State,
		RSSI:    resp.Result.RSSI,
		Dimming: resp.Result.Dimming,
		R:       resp.Result.R,
		G:       resp.Result.G,
		B:       resp.Result.B,
		C:       resp.Result.C,
		W:       resp.Result.W,
		Temp:    resp.Result.Temp,
		SceneID: resp.Result.SceneID,
	}, nil
}

// SetState turns a light on or off
func SetState(ip string, on bool) error {
	req := Request{
		Method: "setState",
		Params: map[string]interface{}{
			"state": on,
		},
	}

	_, err := sendUDP(ip, Port, req)
	return err
}

// SetBrightness sets the brightness (0-100)
func SetBrightness(ip string, brightness int) error {
	if brightness < 0 || brightness > 100 {
		return fmt.Errorf("brightness must be between 0 and 100")
	}

	req := Request{
		Method: "setPilot",
		Params: map[string]interface{}{
			"dimming": brightness,
		},
	}

	_, err := sendUDP(ip, Port, req)
	return err
}

// SetColor sets the RGB color (0-255 for each component)
func SetColor(ip string, r, g, b int) error {
	if r < 0 || r > 255 || g < 0 || g > 255 || b < 0 || b > 255 {
		return fmt.Errorf("RGB values must be between 0 and 255")
	}

	req := Request{
		Method: "setPilot",
		Params: map[string]interface{}{
			"r": r,
			"g": g,
			"b": b,
		},
	}

	_, err := sendUDP(ip, Port, req)
	return err
}

// SetColorTemp sets the color temperature (2200-6500 Kelvin)
func SetColorTemp(ip string, temp int) error {
	if temp < 2200 || temp > 6500 {
		return fmt.Errorf("temperature must be between 2200 and 6500 Kelvin")
	}

	req := Request{
		Method: "setPilot",
		Params: map[string]interface{}{
			"temp": temp,
		},
	}

	_, err := sendUDP(ip, Port, req)
	return err
}

// SetScene sets a predefined scene by ID
func SetScene(ip string, sceneID int) error {
	req := Request{
		Method: "setPilot",
		Params: map[string]interface{}{
			"sceneId": sceneID,
		},
	}

	_, err := sendUDP(ip, Port, req)
	return err
}

// Scene represents a predefined WiZ scene
var Scenes = map[string]int{
	"ocean":       1,
	"romance":     2,
	"sunset":      3,
	"party":       4,
	"fireplace":   5,
	"cozy":        6,
	"forest":      7,
	"pastel":      8,
	"wakeup":      9,
	"bedtime":     10,
	"warmwhite":   11,
	"daylight":    12,
	"coolwhite":   13,
	"nightlight":  14,
	"focus":       15,
	"relax":       16,
	"truecolors":  17,
	"tvtime":      18,
	"plant":       19,
	"spring":      20,
	"summer":      21,
	"fall":        22,
	"deepdive":    23,
	"jungle":      24,
	"mojito":      25,
	"club":        26,
	"christmas":   27,
	"halloween":   28,
	"candlelight": 29,
	"goldenwhite": 30,
	"pulse":       31,
	"steampunk":   32,
}
