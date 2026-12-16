package server

import (
	"context"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func newTestServer() *Server {
	s := NewServer(Config{}, io.Discard, slog.New(slog.DiscardHandler))
	s.typeBarcode = func(context.Context, string) error { return nil }
	return s
}

func TestHealthHandler(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name     string
		method   string
		wantCode int
		wantBody string
	}{
		{name: "get answers ok", method: http.MethodGet, wantCode: 200, wantBody: "OK"},
		{name: "post is refused", method: http.MethodPost, wantCode: 400, wantBody: "ERROR"},
		{name: "delete is refused", method: http.MethodDelete, wantCode: 400, wantBody: "ERROR"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			w := httptest.NewRecorder()
			r := httptest.NewRequest(tc.method, "/health", nil)

			newTestServer().healthHandler(w, r)

			if w.Code != tc.wantCode {
				t.Errorf("status = %d, want %d", w.Code, tc.wantCode)
			}
			if body := strings.TrimSpace(w.Body.String()); body != tc.wantBody {
				t.Errorf("body = %q, want %q", body, tc.wantBody)
			}
		})
	}
}

func TestBarcodeHandler(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name     string
		method   string
		body     string
		wantCode int
		wantBody string
	}{
		{name: "upc", method: http.MethodPost, body: "759606096015", wantCode: 200, wantBody: "759606096015"},
		{name: "upc with ean2", method: http.MethodPost, body: "75960609601501", wantCode: 200, wantBody: "75960609601501"},
		{name: "upc with ean5", method: http.MethodPost, body: "75960609601501211", wantCode: 200, wantBody: "75960609601501211"},
		{name: "not a number", method: http.MethodPost, body: "notanumber", wantCode: 400, wantBody: "ERROR"},
		{name: "too long", method: http.MethodPost, body: "7596060960150121101211", wantCode: 400, wantBody: "ERROR"},
		{name: "too short", method: http.MethodPost, body: "75960609601", wantCode: 400, wantBody: "ERROR"},
		{name: "wrong check digit", method: http.MethodPost, body: "759606096010", wantCode: 400, wantBody: "ERROR"},
		{name: "barcode inside other text", method: http.MethodPost, body: "abc759606096015xyz", wantCode: 400, wantBody: "ERROR"},
		{name: "trailing space", method: http.MethodPost, body: "759606096015 ", wantCode: 400, wantBody: "ERROR"},
		{name: "get is refused", method: http.MethodGet, body: "75960609601501211", wantCode: 400, wantBody: "ERROR"},
		{name: "delete is refused", method: http.MethodDelete, body: "75960609601501211", wantCode: 400, wantBody: "ERROR"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			w := httptest.NewRecorder()
			r := httptest.NewRequest(tc.method, "/barcode", strings.NewReader(tc.body))

			newTestServer().barcodeHandler(w, r)

			if w.Code != tc.wantCode {
				t.Errorf("status = %d, want %d", w.Code, tc.wantCode)
			}
			if body := strings.TrimSpace(w.Body.String()); body != tc.wantBody {
				t.Errorf("body = %q, want %q", body, tc.wantBody)
			}
		})
	}
}

func TestOtherHandler(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name   string
		method string
	}{
		{name: "get", method: http.MethodGet},
		{name: "post", method: http.MethodPost},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			w := httptest.NewRecorder()
			r := httptest.NewRequest(tc.method, "/doesntexist", nil)

			newTestServer().otherHandler(w, r)

			if w.Code != http.StatusNotFound {
				t.Errorf("status = %d, want %d", w.Code, http.StatusNotFound)
			}
		})
	}
}

func TestValidateUPC(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name    string
		barcode string
		want    bool
	}{
		{name: "valid upc", barcode: "844284008570", want: true},
		{name: "wrong check digit", barcode: "844284008571", want: false},
		{name: "valid upc with ean5", barcode: "84428400857000011", want: true},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			got, err := validateUPC(tc.barcode)
			if err != nil {
				t.Fatalf("validateUPC(%q) error = %v", tc.barcode, err)
			}
			if got != tc.want {
				t.Errorf("validateUPC(%q) = %t, want %t", tc.barcode, got, tc.want)
			}
		})
	}
}
