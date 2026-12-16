// Package server serves barcomic's HTTP API, typing each valid barcode it
// receives into the focused window.
package server

import (
	"context"
	"fmt"
	"io"
	"log/slog"
	"net/http"

	"github.com/mdp/qrterminal/v3"

	"github.com/thegraydot/barcomic/internal/keystroke"
)

// Config is where the server listens and what it does with a barcode.
type Config struct {
	Addr         string
	Port         string
	HTTPS        bool
	NoKeystrokes bool
	Session      keystroke.Session
}

// Server answers barcomic's HTTP API.
type Server struct {
	config      Config
	status      io.Writer
	logger      *slog.Logger
	mux         *http.ServeMux
	typeBarcode func(context.Context, string) error
}

// NewServer returns a Server for cfg, writing status lines to status and
// diagnostics to logger.
func NewServer(cfg Config, status io.Writer, logger *slog.Logger) *Server {
	s := &Server{
		config: cfg,
		status: status,
		logger: logger,
		mux:    http.NewServeMux(),
		typeBarcode: func(ctx context.Context, barcode string) error {
			return keystroke.TypeBarcode(ctx, cfg.Session, barcode)
		},
	}
	s.mux.HandleFunc("/health", s.healthHandler)
	s.mux.HandleFunc("/barcode", s.barcodeHandler)
	s.mux.HandleFunc("/", s.otherHandler)
	return s
}

// QRStyle says how Start draws the address as a QR code for the app to scan.
type QRStyle int

const (
	// QRNone draws no code, for a status writer that is not a terminal.
	QRNone QRStyle = iota
	// QRColour draws the code with ANSI background colours.
	QRColour
	// QRHalfBlocks draws the code with Unicode half blocks in the terminal's
	// own colours, for when colour is turned off.
	QRHalfBlocks
)

// Start serves barcodes on cfg's address and port until ctx is cancelled, then
// shuts down, letting requests already running finish, and returns ctx's
// error.
func Start(ctx context.Context, cfg Config, qr QRStyle, status io.Writer, logger *slog.Logger) error {
	srv := NewServer(cfg, status, logger)
	printQRCode(status, cfg.Addr, cfg.Port, qr)
	return srv.serve(ctx)
}

func printQRCode(w io.Writer, addr, port string, style QRStyle) {
	host := addr + ":" + port
	switch style {
	case QRColour:
		qrterminal.GenerateWithConfig(host, qrterminal.Config{
			Level:     qrterminal.M,
			Writer:    w,
			BlackChar: qrterminal.WHITE,
			WhiteChar: qrterminal.BLACK,
			QuietZone: 1,
		})
	case QRHalfBlocks:
		qrterminal.GenerateWithConfig(host, qrterminal.Config{
			Level:      qrterminal.M,
			Writer:     w,
			HalfBlocks: true,
			QuietZone:  1,
		})
	}
	fmt.Fprintf(w, "[*] Starting server using %s:%s\n", addr, port)
}
