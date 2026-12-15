// Command barcomic receives comic book barcodes from the Barcomic Android
// application over HTTP and types them into the active window as keystrokes.
package main

import (
	"fmt"
	"os"

	"github.com/thegraydot/barcomic/cmd"
)

func main() {
	root := cmd.NewRootCmd(os.Stdout, os.Stderr)
	if err := root.Execute(); err != nil {
		fmt.Fprintf(os.Stderr, "[!] %v\n", err)
		os.Exit(1)
	}
}
