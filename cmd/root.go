// Package cmd wires barcomic's command line: it reads the flags, asks for an
// address when none is given, and starts the server in internal/server.
package cmd

import (
	"context"
	"fmt"
	"io"
	"log/slog"
	"net"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/spf13/cobra"
	"golang.org/x/term"

	"github.com/thegraydot/barcomic/internal/keystroke"
	"github.com/thegraydot/barcomic/internal/server"
)

type serverOptions struct {
	addr         string
	port         string
	https        bool
	noKeystrokes bool
	interactive  bool
	debug        bool
}

// NewRootCmd builds barcomic's command tree, writing output to out and errw.
// noColour draws the QR code without colour, as NO_COLOR asks.
func NewRootCmd(noColour bool, out, errw io.Writer) *cobra.Command {
	var opts serverOptions
	root := &cobra.Command{
		Use:   "barcomic",
		Short: "An HTTP API for receiving comic book barcodes",
		Example: `  # Choose an address from a list, then serve
  barcomic

  # Start without the address prompt, once the app knows the address and port
  barcomic -a 192.168.1.100 -p 9876

  # Log each request and barcode without typing anything
  barcomic -s --debug

  # Serve HTTPS with a self-signed certificate
  barcomic -k`,
		SilenceErrors: true,
		SilenceUsage:  true,
		RunE: func(cmd *cobra.Command, _ []string) error {
			return runServer(cmd, opts, noColour)
		},
	}
	root.SetOut(out)
	root.SetErr(errw)

	root.Flags().StringVarP(&opts.addr, "addr", "a", "", "address to listen on, chosen from a list when not given")
	root.Flags().StringVarP(&opts.port, "port", "p", "9999", "port to listen on")
	root.Flags().BoolVarP(&opts.https, "https", "k", false, "serve HTTPS with a self-signed certificate")
	root.Flags().BoolVarP(&opts.noKeystrokes, "no-keystrokes", "s", false, "accept barcodes without typing them")
	root.Flags().BoolVarP(&opts.interactive, "interactive", "i", true, "ask which address to listen on when --addr is not given")
	root.PersistentFlags().BoolVar(&opts.debug, "debug", false, "write diagnostics to stderr")

	root.AddCommand(newVersionCmd())
	return root
}

func runServer(cmd *cobra.Command, opts serverOptions, noColour bool) error {
	status := cmd.ErrOrStderr()
	fmt.Fprintf(status, "[*] barcomic %s\n", Version)

	// A given address skips the interactive prompt
	addr := opts.addr
	if opts.interactive && addr == "" {
		var err error
		addr, err = interactiveNetworkConfiguration(cmd.Context(), cmd.InOrStdin(), status)
		if err != nil {
			return err
		}
	}

	// Validate IP address and port before starting server
	if !validateAddr(cmd.Context(), addr) {
		return fmt.Errorf("invalid IP address %q", addr)
	}
	if !validatePort(opts.port) {
		return fmt.Errorf("invalid port %q", opts.port)
	}

	// The code is escape sequences or block characters, which only a terminal
	// turns into something a phone can scan
	qr := server.QRNone
	if term.IsTerminal(int(os.Stderr.Fd())) {
		qr = server.QRColour
		if noColour {
			qr = server.QRHalfBlocks
		}
	}

	cfg := server.Config{
		Addr:         addr,
		Port:         opts.port,
		HTTPS:        opts.https,
		NoKeystrokes: opts.noKeystrokes,
		Session: keystroke.Session{
			Display:        os.Getenv("DISPLAY"),
			WaylandDisplay: os.Getenv("WAYLAND_DISPLAY"),
		},
	}
	return server.Start(cmd.Context(), cfg, qr, status, newLogger(status, opts.debug))
}

// newLogger builds the diagnostics logger, at Warn unless --debug asked for
// Debug.
func newLogger(w io.Writer, debug bool) *slog.Logger {
	level := slog.LevelWarn
	if debug {
		level = slog.LevelDebug
	}
	return slog.New(slog.NewTextHandler(w, &slog.HandlerOptions{Level: level}))
}

func interactiveNetworkConfiguration(ctx context.Context, in io.Reader, status io.Writer) (string, error) {
	// Get all network interfaces
	interfaces, err := net.Interfaces()
	if err != nil {
		fmt.Fprintf(status, "[!] Could not list network interfaces, using 0.0.0.0: %v\n", err)
		return "0.0.0.0", nil
	}

	var availableInterfaces [][2]string

	// Loop through interfaces
	for _, i := range interfaces {
		addresses, err := i.Addrs()
		if err != nil {
			fmt.Fprintf(status, "[!] Could not read the addresses of %s: %v\n", i.Name, err)
			continue
		}
		for _, address := range addresses {
			// Check address is IP4 and not loopback (127.0.0.1)
			if ipnet, ok := address.(*net.IPNet); ok && !ipnet.IP.IsLoopback() {
				if ipnet.IP.To4() != nil {
					var availableInterface [2]string
					availableInterface[0] = ipnet.IP.String()
					availableInterface[1] = i.Name
					availableInterfaces = append(availableInterfaces, availableInterface)
				}
			}
		}
	}

	fmt.Fprintf(status, "[*] The following addresses are available...\n")
	for i, availableInterface := range availableInterfaces {
		fmt.Fprintf(status, "    [%d] %s (%s)\n", i, availableInterface[0], availableInterface[1])
	}

	// Get address selection from user
	fmt.Fprint(status, "[?] Enter IP address [0.0.0.0]: ")
	addrInput, err := readLine(ctx, in)
	if err != nil {
		return "", err
	}
	addrInput = strings.Trim(addrInput, " ")

	// Set IP to any address - default action
	if addrInput == "" {
		addrInput = "0.0.0.0"
	}

	// Check for valid input address
	if validateAddr(ctx, addrInput) {
		return addrInput, nil
	}

	addrInputInt, err := strconv.Atoi(addrInput)
	if err != nil {
		return "", fmt.Errorf("%q is neither an address nor a listed interface number", addrInput)
	}
	if addrInputInt < 0 || addrInputInt >= len(availableInterfaces) {
		return "", fmt.Errorf("no listed interface is numbered %d", addrInputInt)
	}
	return availableInterfaces[addrInputInt][0], nil
}

// readLine reads one answer from in, or returns ctx's error once ctx is
// cancelled.
//
// A read from a terminal cannot be interrupted, so a cancelled prompt leaves
// its goroutine blocked on stdin. That is safe only because cancellation means
// the process is on its way out.
func readLine(ctx context.Context, in io.Reader) (string, error) {
	answer := make(chan string, 1)
	go func() {
		var line string
		// An empty line is a scan error, and the empty answer it leaves is the
		// default the prompt offers
		_, _ = fmt.Fscanln(in, &line)
		answer <- line
	}()
	select {
	case line := <-answer:
		return line, nil
	case <-ctx.Done():
		return "", ctx.Err()
	}
}

func validateAddr(ctx context.Context, a string) bool {
	if a == "" {
		return false
	}
	// Fast path: valid IP address (IPv4 or IPv6)
	if net.ParseIP(a) != nil {
		return true
	}
	// Fallback: attempt DNS resolution for hostnames
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	addrs, err := net.DefaultResolver.LookupHost(ctx, a)
	return err == nil && len(addrs) > 0
}

func validatePort(p string) bool {
	portInt, err := strconv.ParseInt(p, 10, 0)
	if err != nil {
		return false
	}
	return portInt >= 0 && portInt <= 65535
}
