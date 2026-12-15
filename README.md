# barcomic

![Release Build](https://img.shields.io/github/actions/workflow/status/thegraydot/barcomic_server/tag.yml?style=flat&label=release&logo=github) ![Main Build](https://img.shields.io/github/actions/workflow/status/thegraydot/barcomic_server/main.yml?style=flat&label=main&logo=github)

![Release Version](https://img.shields.io/github/v/release/thegraydot/barcomic_server?style=flat&logo=github) ![Release downloads](https://img.shields.io/github/downloads/thegraydot/barcomic_server/total?style=flat&label=downloads&logo=github)

![Go Version](https://img.shields.io/github/go-mod/go-version/thegraydot/barcomic_server?style=flat&logo=go) ![Code Coverage](https://img.shields.io/badge/Coverage-60.4%25-blue?style=flat&logo=go)

An HTTP API for receiving comic book barcodes from the Barcomic Android application, then typing them into the active window on your computer as keystrokes

## Overview

A USB barcode scanner types each barcode into whichever window has focus, such as a spreadsheet or a web form. barcomic does the same job with a phone. The Barcomic app scans a comic's barcode and sends it over your network. barcomic types it into the focused window and presses Enter. It refuses a barcode whose UPC check digit is wrong, so a misread never reaches your spreadsheet.

barcomic is released for Linux, macOS and Windows. The Barcomic app for Android and iOS is in development, and not yet public. barcomic has no login, so anyone who can reach it can send it barcodes. Run it on a network you trust.

## Installation

barcomic is a single binary. Download one from the [releases page](https://github.com/thegraydot/barcomic_server/releases), or use the installer script:

```sh
curl -fsSL https://github.com/thegraydot/barcomic_server/releases/latest/download/install.sh | bash
```

On Windows, use the PowerShell installer script:

```powershell
irm https://github.com/thegraydot/barcomic_server/releases/latest/download/install.ps1 | iex
```

To build from a clone, which needs the Go version named in `go.mod`, run `make build`. It writes the binary to `dist/barcomic`.

To type keystrokes, barcomic runs a tool your system provides:

- Windows: PowerShell, which is built in.
- macOS: `osascript`, which is built in. Grant Accessibility permission on first run, under System Settings, Privacy & Security, Accessibility.
- Linux on X11: `xdotool`, from your package manager.
- Linux on Wayland: `ydotool`. Start its daemon with `systemctl --user start ydotoold`, and add yourself to the `input` group with `sudo usermod -aG input $USER`.

## Usage

### Start the server

Focus the window the barcodes should go to, then run barcomic from a terminal, or on Windows double-click it. It lists your computer's addresses. Choose the one the app should connect to, usually your Ethernet or Wi-Fi adapter:

```console
$ barcomic
[*] barcomic 1.1.0
[*] The following addresses are available...
    [0] 192.168.1.100 (eth0)
    [1] 192.168.1.101 (wlan0)
[?] Enter IP address [0.0.0.0]: 0
[*] Starting server using 192.168.1.100:9999
[*] Generating TLS certificate...
[*] Starting HTTP server...
```

Before the `Starting server` line, barcomic prints the address and port as a QR code, which the app scans to connect. It draws the code only at a terminal, and with `NO_COLOR` set it uses plain block characters instead of colour.

### Test without the app

Use this to check that the app's device can reach barcomic, or to see where the keystrokes land. Send a barcode from any machine on the network:

```console
$ curl -X POST --data 75960609999300111 http://192.168.1.100:9999/barcode
75960609999300111
```

barcomic types the barcode and presses Enter, and answers with the barcode. A body that is not 12 to 17 digits with a valid UPC check digit gets `400` and `ERROR`.

### Other tasks

The other everyday tasks are one command each:

```sh
# Start without the address prompt, once the app knows the address and port
barcomic -a 192.168.1.100 -p 9876

# Log each request and barcode without typing anything
barcomic -s --debug

# Serve HTTPS with a self-signed certificate
barcomic -k

# Check that barcomic is up, which answers OK
curl http://192.168.1.100:9999/health
```

Run `barcomic --help` for every flag.

## Development

barcomic needs the Go version named in `go.mod`. `make help` lists every target. Before you push, run everything CI runs:

```sh
make ci
```

`make test` runs the tests, and `make build` writes `dist/barcomic`.
