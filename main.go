// Command barcomic receives comic book barcodes from the Barcomic Android
// application over HTTP and types them into the active window as keystrokes.
package main

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/signal"
	"syscall"

	"github.com/thegraydot/barcomic/cmd"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	// Set to anything but the empty string, NO_COLOR draws the QR code without
	// colour, as no-color.org defines it
	noColour := os.Getenv("NO_COLOR") != ""

	root := cmd.NewRootCmd(noColour, os.Stdout, os.Stderr)
	if err := root.ExecuteContext(ctx); err != nil {
		// Stopping the server with Ctrl-C is how it ends, not a failure. Ask the
		// context rather than the error, which may be a cut-off prompt or lookup.
		if errors.Is(ctx.Err(), context.Canceled) {
			os.Exit(130)
		}
		fmt.Fprintf(os.Stderr, "[!] %v\n", err)
		os.Exit(1)
	}
}
