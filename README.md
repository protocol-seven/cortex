# Cortex

A programmable sidebar for your Linux desktop.

## Features

- **System Tray Integration**: Native GTK system tray icon for easy access
- **Sliding Panel UI**: Clean, responsive interface (800px max width, optimized for 27" 2560x1440 monitors)
- **Secure Web Browsing**: Uses system Chromium for secure browsing
- **Profile Management**: Persistent user profile storage across sessions
- **Multi-Format Packaging**: Available as Snap, Deb, AppImage, and Flatpak packages

## Supported Distributions

- Ubuntu
- Linux Mint
- Fedora
- Pop!_OS

## Prerequisites

### Development Dependencies

Install required development libraries:

```bash
# Quick install (requires sudo)
./install-deps.sh

# Manual installation on Ubuntu/Debian
sudo apt install libgtk-3-dev libx11-dev pkg-config libglib2.0-dev libcairo2-dev

# Manual installation on Fedora
sudo dnf install gtk3-devel libX11-devel pkg-config glib2-devel cairo-devel
```

### Runtime Dependencies

- System Chromium browser
- GTK 3
- X11

## Installation

### From Packages

**Snap Package:**
```bash
# Install from snap store (when available)
sudo snap install cortex
```

**Debian Package:**
```bash
# Install .deb package
sudo dpkg -i cortex_*.deb
sudo apt-get install -f  # Fix any dependency issues
```

**AppImage:**
```bash
# Download and run AppImage
chmod +x cortex-*.AppImage
./cortex-*.AppImage
```

**Flatpak:**
```bash
# Install Flatpak package
flatpak install cortex.flatpak
```

### From Source

**Build and Install:**
```bash
# Clone the repository
git clone <repository-url>
cd cortex

# Install Go dependencies
make deps

# Build the application
make build

# Run the application
./cortex
```

## Development

### Build Commands

```bash
# Install Go dependencies
make deps
# or
go mod tidy

# Build the application
make build
# or
CGO_ENABLED=1 go build -o cortex .

# Run the application
./cortex

# Clean build artifacts
make clean

# Run tests
make test
# or 
go test ./...
```

### Packaging Commands

```bash
# Package as snap
make snap

# Build debian package
make deb

# Build AppImage
make appimage

# Build Flatpak
make flatpak
```

## Architecture

### Core Components

- **UI Framework**: GTK for native Linux GUI
- **System Integration**: X11 for tray icon and window management
- **Web Engine**: System Chromium (external dependency)
- **Storage**: Local folder for user profile information

### Project Structure

```
cortex/
├── main.go              # Main application entry point
├── tray.go              # System tray integration (GTK StatusIcon)
├── panel.go             # Sliding panel UI implementation
├── storage.go           # Profile storage management
├── go.mod               # Go module definition
├── Makefile             # Build and packaging commands
├── snapcraft.yaml       # Snap packaging configuration
├── cortex.desktop       # Desktop entry file
├── install-deps.sh      # Development dependency installer
├── debian/              # Debian packaging files
│   ├── control          # Package metadata
│   └── rules            # Build rules
└── .context/            # Planning documents
    ├── plan.md          # Main project overview
    └── plan.*.md        # Feature-specific plans
```

## Security

- Web browsing is sandboxed and secure through system Chromium
- Profile storage uses appropriate file permissions
- Each packaging format implements security according to its model

## Contributing

1. Fork the repository
2. Create a feature branch
3. Make your changes
4. Test across supported distributions
5. Submit a pull request

### Testing

All features should be validated across:
- Ubuntu, Linux Mint, Fedora, and Pop!_OS
- All packaging formats (Snap, Deb, AppImage, Flatpak)

## License

See [LICENSE](LICENSE) file for details.

## Support

For issues and questions, please open an issue on the project tracker: https://github.com/protocol-seven/cortex/issues