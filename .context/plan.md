# Project Plan for "cortex" App

## 1. Technology Stack
- **Language:** Go
- **UI Framework:** GTK (for native Linux GUI)
- **System Integration:** X11 (for tray icon and window management)
- **Web Rendering:** Chromium (must be installed on the system, used for secure web browsing)
- **Packaging:** Snap (for easy installation on Ubuntu, Linux Mint, Fedora, Pop!_OS)

## 2. Core Features
- **Snap Packaging:** Build and publish as a snap named "cortex" (`snap install cortex`)
- **Cross-Distro Support:** Ensure compatibility with Ubuntu, Linux Mint, Fedora, Pop!_OS
- **Web Engine Integration:** Use system Chromium for rendering the setup URL (`https://VERSION.launcher.cortex.protocol7.net`)
- **Device Storage:** Access and manage a folder for storing user profile information
- **System Tray Icon:** Add an icon to the system tray; clicking opens the app panel
- **Panel UI:** Panel slides open, max width 800px, optimized for 27" 2560x1440 monitors

## 3. Major Tasks

### A. Initial Setup
- Set up Go project structure
- Integrate GTK for UI
- Set up X11 for tray icon and window management

### B. Web Rendering
- Detect and use system Chromium for web browsing
- Implement secure browsing to the setup URL

### C. Storage Management
- Define and manage a folder for profile storage (permissions, access)

### D. Tray and Panel UI
- Implement system tray icon using X11/GTK
- Create sliding panel UI (max 800px width)

### E. Snap Packaging
- Create snapcraft.yaml for packaging
- Test installation and operation on all target distros

### F. Testing & QA
- Test on Ubuntu, Linux Mint, Fedora, Pop!_OS
- Validate tray, panel, storage, and web rendering

### G. Documentation & Publishing
- Write usage and setup instructions
- Publish snap to Snap Store
