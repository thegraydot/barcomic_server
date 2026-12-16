package server

import (
	"context"
	"crypto/tls"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"regexp"
	"strconv"
	"time"
)

var responseOK = []byte("OK")
var responseError = []byte("ERROR")

// barcodeRegexp matches strings that are entirely 12-17 digits
// Compiled once at package init. Anchors prevent partial matches
var barcodeRegexp = regexp.MustCompile(`^\d{12,17}$`)

func (s *Server) serve(ctx context.Context) error {
	server := &http.Server{
		Addr:         s.config.Addr + ":" + s.config.Port,
		Handler:      s.mux,
		ReadTimeout:  5 * time.Second,
		WriteTimeout: 10 * time.Second,
		IdleTimeout:  15 * time.Minute,
	}
	listen := server.ListenAndServe
	scheme := "HTTP"

	fmt.Fprintln(s.status, "[*] Generating TLS certificate...")
	if s.config.HTTPS {
		tlsCert, err := GenerateTLSCertificate(s.config.Addr, s.config.Port)
		if err != nil {
			return err
		}
		server.TLSConfig = &tls.Config{
			Certificates: []tls.Certificate{tlsCert},
		}
		listen = func() error { return server.ListenAndServeTLS("", "") }
		scheme = "HTTPS"
	}

	fmt.Fprintf(s.status, "[*] Starting %s server...\n\n", scheme)
	served := make(chan error, 1)
	go func() { served <- listen() }()

	select {
	case err := <-served:
		return err
	case <-ctx.Done():
	}

	// The parent is already cancelled, so shutting down with it would fail at once
	shutdownCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 5*time.Second)
	defer cancel()
	if err := server.Shutdown(shutdownCtx); err != nil {
		return fmt.Errorf("shut down the server: %w", err)
	}
	<-served
	return ctx.Err()
}

func (s *Server) logRequest(req *http.Request) {
	s.logger.Debug("request",
		slog.String("method", req.Method),
		slog.String("remote", req.RemoteAddr),
		slog.String("uri", req.RequestURI))
}

func (s *Server) healthHandler(w http.ResponseWriter, req *http.Request) {
	s.logRequest(req)
	if req.Method == "GET" {
		w.WriteHeader(http.StatusOK)
		w.Write(responseOK)
		return
	} else {
		w.WriteHeader(http.StatusBadRequest)
		w.Write(responseError)
		return
	}
}

func (s *Server) barcodeHandler(w http.ResponseWriter, req *http.Request) {
	s.logRequest(req)
	if req.Method == "POST" {
		// UPC + EAN5 is longest barcode with 17 chars
		// So set max byte length to 20
		req.Body = http.MaxBytesReader(w, req.Body, 20)
		buffer, err := io.ReadAll(req.Body)
		if err != nil {
			w.WriteHeader(http.StatusBadRequest)
			w.Write(responseError)
			return
		}

		bufferString := string(buffer)

		// Check request body is digits with anchored match
		if !barcodeRegexp.MatchString(bufferString) {
			w.WriteHeader(http.StatusBadRequest)
			w.Write(responseError)
			return
		}

		// Check request body is a valid UPC
		valid, err := validateUPC(bufferString)
		if err != nil || !valid {
			w.WriteHeader(http.StatusBadRequest)
			w.Write(responseError)
			return
		}

		typed := false
		if !s.config.NoKeystrokes {
			if err := s.typeBarcode(req.Context(), bufferString); err != nil {
				s.logger.Warn("keystroke injection failed", slog.Any("error", err))
			} else {
				typed = true
			}
		}

		s.logger.Debug("received barcode", slog.String("barcode", bufferString), slog.Bool("typed", typed))

		w.WriteHeader(http.StatusOK)
		w.Write(buffer)
		return
	} else {
		w.WriteHeader(http.StatusBadRequest)
		w.Write(responseError)
		return
	}
}

func (s *Server) otherHandler(w http.ResponseWriter, req *http.Request) {
	s.logRequest(req)
	if req.URL.Path != "/" {
		http.NotFound(w, req)
		return
	}
}

func validateUPC(barcode string) (bool, error) {
	// Extract first 11 digits of barcode
	barcodePrefix := barcode[0:11]
	// Extract last (check) digit from barcode
	checkDigit := barcode[11:12]

	// Sum all digits
	// Even digits are multiplied by 3
	sum := 0
	for i, v := range barcodePrefix {
		value, err := strconv.Atoi(string(v))
		if err != nil {
			return false, fmt.Errorf("non-digit at position %d: %w", i, err)
		}
		if i%2 == 0 {
			sum += 3 * value
		} else {
			sum += value
		}
	}

	result := (10 - sum%10) % 10
	checkDigitInt, err := strconv.Atoi(string(checkDigit))
	if err != nil {
		return false, fmt.Errorf("non-digit check character: %w", err)
	}
	return result == checkDigitInt, nil
}
