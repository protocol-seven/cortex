BINARY_NAME=cortex
VERSION=1.0.0

.PHONY: build clean install test deps snap deb appimage flatpak

# Build the application
build:
	go build -o $(BINARY_NAME) .

# Install dependencies
deps:
	go mod tidy
	go mod download

# Clean build artifacts
clean:
	go clean
	rm -f $(BINARY_NAME)

# Run tests
test:
	go test ./...

# Install locally
install: build
	sudo cp $(BINARY_NAME) /usr/local/bin/
	sudo cp cortex.desktop /usr/share/applications/

# Package as snap
snap:
	snapcraft

# Build debian package
deb:
	dpkg-buildpackage -us -uc

# Build AppImage (requires appimagetool)
appimage:
	mkdir -p AppDir/usr/bin
	cp $(BINARY_NAME) AppDir/usr/bin/
	cp cortex.desktop AppDir/
	appimagetool AppDir $(BINARY_NAME)-$(VERSION)-x86_64.AppImage

# Build Flatpak (requires manifest file)
flatpak:
	flatpak-builder build net.protocol7.cortex.json --install --user

# Development server (just runs the app)
dev: build
	./$(BINARY_NAME)