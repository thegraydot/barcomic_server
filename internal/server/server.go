package server

import (
	"fmt"
	"io"
	"log/slog"
	"net/http"

	"github.com/mdp/qrterminal/v3"

	"github.com/thegraydot/barcomic/internal/keystroke"
)

type Config struct {
	addr              string
	port              string
	enableHttps       bool
	disableKeystrokes bool
}

type Server struct {
	config      Config
	status      io.Writer
	logger      *slog.Logger
	mux         *http.ServeMux
	typeBarcode func(string) error
}

func NewServer(cfg Config, status io.Writer, logger *slog.Logger) *Server {
	s := &Server{
		config:      cfg,
		status:      status,
		logger:      logger,
		mux:         http.NewServeMux(),
		typeBarcode: keystroke.TypeBarcode,
	}
	s.mux.HandleFunc("/health", s.healthHandler)
	s.mux.HandleFunc("/barcode", s.barcodeHandler)
	s.mux.HandleFunc("/", s.otherHandler)
	return s
}

func Start(addr, port string, enableHttps, disableKeystrokes bool, status io.Writer, logger *slog.Logger) {
	cfg := Config{
		addr:              addr,
		port:              port,
		enableHttps:       enableHttps,
		disableKeystrokes: disableKeystrokes,
	}
	srv := NewServer(cfg, status, logger)
	printQRCode(status, srv.config.addr, srv.config.port)
	srv.startRestAPI()
}

func printQRCode(w io.Writer, addr, port string) {
	qrconfig := qrterminal.Config{
		Level:     qrterminal.M,
		Writer:    w,
		BlackChar: qrterminal.WHITE,
		WhiteChar: qrterminal.BLACK,
		QuietZone: 1,
	}
	host := addr + ":" + port
	qrterminal.GenerateWithConfig(host, qrconfig)
	fmt.Fprintf(w, "[*] Starting server using %s:%s\n", addr, port)
}
