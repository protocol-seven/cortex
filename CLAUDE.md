# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## Project Overview

Cortex is a Linux desktop application built in Go that provides:
- System tray integration with GTK and X11
- Web rendering via system Chromium for secure browsing to `https://VERSION.launcher.cortex.protocol7.net`
- Sliding panel UI (max 800px width, optimized for 27" 2560x1440 monitors)
- User profile storage management
- Multi-format packaging: Snap, Deb, AppImage, and Flatpak

## Architecture

### Core Components
- **UI Framework:** GTK for native Linux GUI
- **System Integration:** X11 for tray icon and window management
- **Web Engine:** System Chromium (external dependency)
- **Storage:** Local folder for user profile information
- **Target Distributions:** Ubuntu, Linux Mint, Fedora, Pop!_OS

### Key Features
- System tray icon that opens sliding panel on click
- Secure web browsing within the app using system Chromium
- Profile data persistence across sessions
- Multi-distro packaging support

## Development Commands

### Prerequisites
```bash
# Install development dependencies (requires sudo)
./install-deps.sh

# Or manually install on Ubuntu/Debian:
# sudo apt install libgtk-3-dev libx11-dev pkg-config libglib2.0-dev libcairo2-dev
```

### Build Commands
```bash
# Install Go dependencies
make deps
# or
go mod tidy

# Build the application (requires GTK dev libraries)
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
# or
snapcraft

# Build debian package
make deb
# or
dpkg-buildpackage -us -uc

# Build AppImage
make appimage

# Build Flatpak
make flatpak
```

## Project Structure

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

## Implementation Notes

### Dependencies
- Go (for main application)
- GTK development headers (for UI)
- X11 development headers (for tray integration)
- System Chromium (runtime dependency for web rendering)

### Security Considerations
- Web browsing must be sandboxed and secure
- Storage folder permissions need careful management
- Package formats have different permission models to consider

### Multi-Platform Packaging
The application targets four packaging formats, each with specific requirements:
- **Snap:** Confined environment with specific plugs needed
- **Deb:** Traditional package manager integration
- **AppImage:** Portable single-file distribution
- **Flatpak:** Sandboxed application runtime

### Testing Strategy
All features must be validated across Ubuntu, Linux Mint, Fedora, and Pop!_OS for each packaging format.