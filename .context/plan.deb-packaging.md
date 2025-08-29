## Goals
- Create debian packaging files for cortex
- Test installation and operation on all target distros

## Steps
1. Write debian control files (debian/control, debian/rules, etc.)
2. Build .deb package using dpkg-buildpackage or equivalent
3. Test installation on Ubuntu, Linux Mint, Pop!_OS
4. Fix any packaging or permission issues

## Multi-Format Packaging
In addition to Deb, ensure the app is packaged as Snap, AppImage, and Flatpak. Document differences and required steps for each format.

## Deliverables
- Working .deb package
- Verified installation on all target distros
