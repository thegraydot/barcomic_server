// Command barcomic receives comic book barcodes from the Barcomic Android
// application over HTTP and types them into the active window as keystrokes.
package main

import (
	"fmt"
	"os"

	"github.com/thegraydot/barcomic/cmd"
)

func main() {
	// Set to anything but the empty string, NO_COLOR draws the QR code without
	// colour, as no-color.org defines it
	noColour := os.Getenv("NO_COLOR") != ""

	root := cmd.NewRootCmd(noColour, os.Stdout, os.Stderr)
	if err := root.Execute(); err != nil {
		fmt.Fprintf(os.Stderr, "[!] %v\n", err)
		os.Exit(1)
	}
}
