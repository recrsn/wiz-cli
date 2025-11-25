# WiZ Light CLI

A command-line interface for controlling WiZ smart lights locally over UDP.

## Features

- **Discovery**: Find all WiZ lights on your network
- **Power Control**: Turn lights on/off
- **Brightness**: Adjust brightness (0-100%)
- **RGB Colors**: Set custom RGB colors
- **Color Temperature**: Adjust warm/cool white (2200-6500K)
- **Scenes**: Apply 32 built-in WiZ scenes

## Installation

```bash
go build -o wiz-cli
```

Or install directly:

```bash
go install github.com/recrsn/wiz-cli@latest
```

## Usage

### Discover lights

```bash
wiz-cli discover
```

### Get light state

```bash
wiz-cli state 192.168.1.100
```

### Turn on/off

```bash
wiz-cli on 192.168.1.100
wiz-cli off 192.168.1.100
```

### Set brightness (0-100)

```bash
wiz-cli brightness 192.168.1.100 75
```

### Set RGB color (0-255 for each channel)

```bash
wiz-cli color 192.168.1.100 255 0 0  # Red
wiz-cli color 192.168.1.100 0 255 0  # Green
wiz-cli color 192.168.1.100 0 0 255  # Blue
```

### Set color temperature (2200-6500 Kelvin)

```bash
wiz-cli temp 192.168.1.100 2700   # Warm white
wiz-cli temp 192.168.1.100 6500   # Cool white
```

### Apply a scene

```bash
wiz-cli scene 192.168.1.100 ocean
wiz-cli scene 192.168.1.100 sunset
wiz-cli scene 192.168.1.100 party
```

### List all available scenes

```bash
wiz-cli scenes
```

## How It Works

The CLI communicates with WiZ lights using the local UDP protocol on port 38899. No cloud connection or internet access is required. The lights must be on the same network as the device running the CLI.

## Protocol Details

WiZ lights use a simple JSON-based UDP protocol for local control:
- **Control Port**: 38899 (commands sent to lights)
- **Discovery Port**: 38900 (responses received during discovery)
- **Format**: JSON messages over UDP

## License

MIT
