#!/bin/bash

# Install development dependencies for Cortex

echo "Installing GTK and X11 development libraries..."

# Ubuntu/Debian
if command -v apt-get &> /dev/null; then
    sudo apt update
    sudo apt install -y libgtk-3-dev libx11-dev pkg-config libglib2.0-dev libcairo2-dev
    echo "Dependencies installed successfully!"
    exit 0
fi

# Fedora
if command -v dnf &> /dev/null; then
    sudo dnf install -y gtk3-devel libX11-devel pkgconfig glib2-devel cairo-devel
    echo "Dependencies installed successfully!"
    exit 0
fi

# Arch Linux
if command -v pacman &> /dev/null; then
    sudo pacman -S gtk3 libx11 pkgconf glib2 cairo
    echo "Dependencies installed successfully!"
    exit 0
fi

echo "Unsupported distribution. Please install GTK3 and X11 development libraries manually."
exit 1