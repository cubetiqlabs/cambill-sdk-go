package cambill_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	cambill "github.com/cubetiqlabs/cambill-sdk-go"
)

func TestKHQRImageURLAndRender(t *testing.T) {
	u, err := cambill.KHQRImageURL("000201010212...", &cambill.KHQROptions{
		Format: cambill.KHQRFormatPNG,
	})
	if err != nil {
		t.Fatalf("KHQRImageURL: %v", err)
	}
	if !strings.HasPrefix(u, "https://cambill.cubis.tech/v1/khqr?") || !strings.Contains(u, "format=png") {
		t.Fatalf("unexpected KHQR URL: %q", u)
	}

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/v1/khqr" || r.URL.Query().Get("qr_string") != "000201" {
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		w.Header().Set("Content-Type", "image/svg+xml")
		_, _ = w.Write([]byte("<svg></svg>"))
	}))
	defer srv.Close()

	svg, err := cambill.RenderKHQR(context.Background(), "000201", &cambill.KHQROptions{
		BaseURL: srv.URL,
		Format:  cambill.KHQRFormatSVG,
	})
	if err != nil || string(svg) != "<svg></svg>" {
		t.Fatalf("RenderKHQR: %q err=%v", string(svg), err)
	}
}
