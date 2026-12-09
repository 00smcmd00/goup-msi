# goup-msi

A lightweight CLI utility for Windows that checks for the latest stable Go release, downloads the official `.msi` installer, verifies its SHA256 checksum, and launches the standard Windows installer.

## Features

- Checks the currently installed Go version (`go env GOVERSION`).
- Fetches the latest stable Windows release (`amd64` / `arm64` / `386`) from `go.dev`.
- Displays a real-time progress bar with download speed and ETA.
- Verifies the SHA256 checksum before launching the installer.
- Automatically cleans up the temporary `.msi` file after installation.

## Installation

### Download Binary (Recommended)
1. Go to the [Releases](https://github.com/00smcmd00/goup-msi/releases) page.
2. Download `goup-msi-windows-amd64.zip` (or `arm64` / `386` depending on your system).
3. Extract the `.exe` file and run it from your terminal or move it to a folder included in your `PATH`.

### Install via Go
```bash
go install https://github.com/00smcmd00/goup-msi
```

## Usage

Run the tool in your terminal (PowerShell or CMD):

```bash
goup-msi
```

If a newer stable version is available, press `y` to download and start the official Go installer.

## Requirements

- Windows (64-bit `amd64` or `arm64`)
- No third-party dependencies (built using only the Go standard library)

## License

MIT
