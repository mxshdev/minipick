package infra

import (
	"github.com/mxshdev/minipick/libs/domain"
	"image"
	"image/png"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"
)

func TestDownload(t *testing.T) {
	root, err := os.OpenRoot(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	defer root.Close()
	g := domain.Game{Folder: "GB", Title: "A & B [!]", Provider: "Test"}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/Test/Named_Boxarts/A _ B [!].png" {
			t.Error(r.URL.Path)
		}
		if err := png.Encode(w, image.NewRGBA(image.Rect(0, 0, 600, 1200))); err != nil {
			t.Error(err)
		}
	}))
	defer srv.Close()
	c := Covers{Root: root, Base: srv.URL, Client: srv.Client()}
	if err = c.Fetch(g); err != nil {
		t.Fatal(err)
	}
	f, err := root.Open(g.Cover())
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	cfg, err := png.DecodeConfig(f)
	if err != nil || cfg.Width != 180 || cfg.Height != 360 {
		t.Fatal(cfg, err)
	}
}
func TestInvalidImage(t *testing.T) {
	root, err := os.OpenRoot(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	defer root.Close()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { _, _ = w.Write([]byte("not an image")) }))
	defer srv.Close()
	c := Covers{Root: root, Base: srv.URL, Client: srv.Client()}
	if c.Fetch(domain.Game{Folder: "GB", Title: "test"}) == nil {
		t.Fatal("accepted invalid PNG")
	}
	if _, err = root.Stat("Roms"); !os.IsNotExist(err) {
		t.Fatal(err)
	}
}
