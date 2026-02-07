# Installation Guide - SwitchList NG

This guide covers installation for all supported platforms.

## Table of Contents

- [Windows](#windows)
- [macOS](#macos)
- [Linux](#linux)
- [Building from Source](#building-from-source)

---

## Windows

### Installation via MSI Installer (Recommended)

1. Download the latest `.msi` installer from [GitHub Releases](https://github.com/Dylan-M/switchlist-ng/releases)
2. Double-click the installer
3. Follow the installation wizard:
   - Accept the license agreement
   - Choose installation directory (default: `C:\Program Files\SwitchList NG`)
   - Select components to install
4. Click **Install**
5. Click **Finish**

SwitchList NG will be installed and added to Start Menu.

### Launch Application

- Click **Start** → **SwitchList NG**
- Or run from command line: `switchlist-ng`

### Portable Executable (No Installation)

Alternatively, use the portable `.exe`:

1. Download `switchlist-ng-windows-amd64.exe` from [Releases](https://github.com/Dylan-M/switchlist-ng/releases)
2. Place in a directory of your choice
3. Double-click to run (no installation required)

### System Requirements

- **Windows**: Windows 10 (21H2) or later, or Windows 11
- **RAM**: 4 GB minimum, 8 GB recommended
- **Disk Space**: 500 MB available
- **Display**: 1024×768 minimum, 1920×1080 recommended

### Troubleshooting

**"Cannot find the path specified"**
- The installation path may contain special characters. Reinstall to `C:\Program Files\SwitchList NG`

**"This app can't run on your PC"**
- You may need to install Visual C++ Runtime: Download from [Microsoft](https://support.microsoft.com/en-us/help/2977003/the-latest-supported-visual-c-downloads)

**Application won't start**
- Right-click → **Properties** → **Compatibility**
- Try running in compatibility mode for Windows 10

---

## macOS

### Installation via DMG Installer (Recommended)

1. Download the latest `.dmg` file from [GitHub Releases](https://github.com/Dylan-M/switchlist-ng/releases)
2. Double-click to mount the DMG
3. Drag **SwitchList NG** to the **Applications** folder
4. Wait for the copy to complete
5. Eject the DMG

### Launch Application

- Open **Finder** → **Applications** → **SwitchList NG**
- Or use Spotlight: **Cmd+Space**, type "SwitchList NG", press Enter

### First Launch - Security Warning

On first launch, you may see a security warning since the app is not signed with an Apple Developer certificate:

1. Right-click the application
2. Select **Open**
3. Click **Open** in the dialog that appears
4. Subsequent launches will not show this warning

### Homebrew Installation (Alternative)

If you have Homebrew installed:

```bash
brew tap Dylan-M/switchlist-ng
brew install switchlist-ng
```

To upgrade:
```bash
brew upgrade switchlist-ng
```

### System Requirements

- **macOS**: 11.0 (Big Sur) or later
- **Processor**: Intel or Apple Silicon (M1/M2/M3)
- **RAM**: 4 GB minimum, 8 GB recommended
- **Disk Space**: 300 MB available

### Troubleshooting

**"SwitchList NG cannot be opened because the developer cannot be verified"**
- This is normal for unsigned apps. See "First Launch - Security Warning" above

**Application crashes on startup**
- Ensure your macOS version is 11.0 or later
- Try removing the app and reinstalling
- Check system logs: **Console.app** → filter for "switchlist"

**Performance issues on M1/M2 Mac**
- The app runs via Rosetta 2 emulation
- Native Apple Silicon support may be added in a future release

---

## Linux

### Installation via Package Managers

**Debian/Ubuntu (.deb)**

```bash
# Add repository (if applicable)
# Download the .deb file
sudo dpkg -i switchlist-ng-*.deb

# Or use apt if added to a repository
sudo apt update
sudo apt install switchlist-ng
```

**Fedora/RHEL (.rpm)**

```bash
sudo dnf install switchlist-ng-*.rpm
```

**Alpine Linux (.apk)**

```bash
apk add switchlist-ng
```

**Arch Linux (AUR)**

```bash
# Using yay
yay -S switchlist-ng

# Using makepkg
git clone https://aur.archlinux.org/switchlist-ng.git
cd switchlist-ng
makepkg -si
```

**Snap**

```bash
snap install switchlist-ng
```

### Installation from Tarball

If using a tarball:

```bash
# Download
wget https://github.com/Dylan-M/switchlist-ng/releases/download/v0.0.1-alpha/switchlist-ng-linux-amd64.tar.gz

# Extract
tar xzf switchlist-ng-linux-amd64.tar.gz

# Install (optional, or run directly)
sudo install -Dm755 switchlist-ng /usr/local/bin/switchlist-ng
```

### Launch Application

After installation:

```bash
switchlist-ng
```

Or if installed locally:

```bash
./switchlist-ng
```

### Desktop Entry (Optional)

To add to application menu, create `~/.local/share/applications/switchlist-ng.desktop`:

```ini
[Desktop Entry]
Version=1.0
Type=Application
Name=SwitchList NG
Comment=Model Railroad Layout Manager
Exec=switchlist-ng
Icon=switchlist-ng
Categories=Utility;
```

Then run:
```bash
update-desktop-database ~/.local/share/applications
```

### System Requirements

- **Linux Kernel**: 5.10+ recommended
- **Distributions**: Ubuntu 20.04+, Fedora 33+, Debian 11+, Alpine 3.15+, Arch current
- **RAM**: 4 GB minimum, 8 GB recommended
- **Disk Space**: 200 MB available
- **Display Server**: X11 or Wayland

### X11/Display Issues

If the application doesn't display:

```bash
# Check X11 availability
echo $DISPLAY

# If empty, you may need X11 or Wayland
# For headless systems, see "Headless Mode" below
```

### Required Libraries

Most systems have these by default. If you get "missing library" errors, install:

**Ubuntu/Debian:**
```bash
sudo apt install libx11-6 libgl1 libxxf86vm1
```

**Fedora/RHEL:**
```bash
sudo dnf install libX11 libGL libXxf86vm
```

**Alpine:**
```bash
apk add libx11 libgl mesa-libs
```

### Headless Mode (Server)

To run SwitchList NG on a headless server with observability:

```bash
# Create config file: ~/.switchlist-ng/config.yml
# Set otel.enabled: true for tracing
# Set server.port: 8080

switchlist-ng

# Access via web/API at http://localhost:8080
```

### Troubleshooting

**"command not found: switchlist-ng"**
- Ensure `/usr/local/bin` is in your PATH: `echo $PATH`
- Or use full path: `/usr/local/bin/switchlist-ng`

**X11 connection error**
- On X11 systems: `export DISPLAY=:0` before running
- On Wayland: Should work automatically; if not, try running under X11

**"Cannot allocate memory"**
- System may be low on resources. Close other applications.

**Crash with stack trace mentioning OpenGL**
- Update your graphics drivers
- On Linux: `sudo update-alternatives --config x-cg-gl-virtualenvwrapper`

---

## Building from Source

### Prerequisites

- **Go**: 1.22.4 or later
- **Node.js**: 20.x or later
- **npm**: 10.x or later
- **Git**: 2.40+

For GUI builds, additional dependencies are needed:

**Linux (Ubuntu/Debian):**
```bash
sudo apt update
sudo apt install -y pkg-config libx11-dev libxrandr-dev libxi-dev \
  libxcursor-dev libxinerama-dev libgl1-mesa-dev libglu1-mesa-dev \
  mesa-common-dev libasound2-dev libdbus-1-dev libxkbcommon-dev \
  libxxf86vm-dev
```

**macOS:**
```bash
# Xcode command line tools
xcode-select --install
```

**Windows:**
- Install [Visual Studio Build Tools](https://visualstudio.microsoft.com/downloads/)
- Select "Desktop development with C++"

### Clone Repository

```bash
git clone https://github.com/Dylan-M/switchlist-ng.git
cd switchlist-ng
```

### Build

**Full application (with UI):**
```bash
make build
# Output: ./bin/switchlist-ng
```

**Development mode (with live reload):**
```bash
make dev
```

**Backend only (CLI):**
```bash
go build -o switchlist-ng ./main.go
```

**Frontend only (React):**
```bash
cd ui
npm install
npm run build
# Output: ui/dist/
```

### Run

```bash
# Full application
./bin/switchlist-ng

# Or with configuration
export SWITCHLIST_CONFIG=~/.switchlist-ng/config.yml
./bin/switchlist-ng
```

### Troubleshooting Build Issues

**"go: command not found"**
- Install Go: https://golang.org/doc/install

**"npm: command not found"**
- Install Node.js: https://nodejs.org/

**CGO linking errors on Linux**
- Install development headers: See prerequisites above

**macOS M1/M2 "unsupported relocation" errors**
- Ensure you're using a recent Go version (1.22.4+)

---

## Upgrade

### Windows

1. Download the new MSI installer
2. Run the installer (it will replace the previous version)
3. Follow the wizard

### macOS

1. Download the new DMG
2. Drag the new version to Applications (choose to replace)
3. The old version will be replaced

Or with Homebrew:
```bash
brew upgrade switchlist-ng
```

### Linux

**With package manager:**
```bash
# Debian/Ubuntu
sudo apt update && sudo apt upgrade switchlist-ng

# Fedora
sudo dnf upgrade switchlist-ng

# AUR
yay -S switchlist-ng

# Arch
pacman -Syu switchlist-ng
```

**Manual update:**
1. Download the new package
2. Reinstall following the original installation method

---

## Data and Configuration

### Configuration File

Create `~/.switchlist-ng/config.yml`:

```yaml
server:
  port: 8080
  bind: "127.0.0.1"

database:
  path: "~/.switchlist-ng/layouts.db"

otel:
  enabled: false
  endpoint: "http://localhost:4317"

logging:
  level: "info"
  format: "json"
```

### Data Location

Layouts and configuration are stored in:

- **Windows**: `%APPDATA%\SwitchList NG\`
- **macOS**: `~/Library/Application Support/SwitchList NG/`
- **Linux**: `~/.switchlist-ng/`

### Backing Up Your Data

1. Locate your data directory (see above)
2. Copy the entire directory to a backup location
3. Or export layouts via the app: **File → Export**

---

## Uninstall

### Windows

1. **Settings** → **Apps** → **Apps & features**
2. Find "SwitchList NG"
3. Click → **Uninstall**
4. Follow the uninstall wizard

### macOS

1. Open **Finder** → **Applications**
2. Find "SwitchList NG"
3. Right-click → **Move to Trash**
4. To completely remove, also delete: `~/Library/Application Support/SwitchList NG/`

### Linux

**With package manager:**
```bash
# Ubuntu/Debian
sudo apt remove switchlist-ng

# Fedora
sudo dnf remove switchlist-ng

# AUR
yay -R switchlist-ng
```

**Manual:**
```bash
# Remove binary
sudo rm /usr/local/bin/switchlist-ng

# Remove desktop entry (optional)
rm ~/.local/share/applications/switchlist-ng.desktop
```

---

## Getting Help

- **Troubleshooting**: See [TROUBLESHOOTING.md](./TROUBLESHOOTING.md)
- **User Guide**: See [USER_GUIDE.md](./USER_GUIDE.md)
- **Issues**: Report at https://github.com/Dylan-M/switchlist-ng/issues

---

**Version**: v0.0.1-alpha  
**Last Updated**: February 7, 2026
