package infra

import (
	"bytes"
	"mime/multipart"
	"net/http/httptest"
	"os"
	"testing"
)

func TestReceive(t *testing.T) {
	root, e := os.OpenRoot(t.TempDir())
	if e != nil {
		t.Fatal(e)
	}
	defer func() { _ = root.Close() }()
	if err := root.MkdirAll("Emu/GBA", 0755); err != nil {
		t.Fatal(err)
	}
	if err := root.WriteFile("Emu/GBA/launch.sh", nil, 0644); err != nil {
		t.Fatal(err)
	}
	handler := Receiver(root, "local")
	for _, tc := range []struct {
		url, file, data string
		status          int
	}{
		{"/bad", "Game.gba", "test", 404}, {"/local", "Game.sh", "test", 400}, {"/local", "Empty.gba", "", 400},
		{"/local", "Game.gba", "original", 201}, {"/local", "Game.gba", "replace", 409}, {"/local", "Test.gb", "data", 400},
	} {
		var b bytes.Buffer
		w := multipart.NewWriter(&b)
		f, e := w.CreateFormFile("game", tc.file)
		if e != nil {
			t.Fatal(e)
		}
		_, _ = f.Write([]byte(tc.data))
		_ = w.Close()
		r := httptest.NewRequest("POST", tc.url, &b)
		r.Header.Set("Content-Type", w.FormDataContentType())
		res := httptest.NewRecorder()
		handler.ServeHTTP(res, r)
		if res.Code != tc.status {
			t.Fatal(tc, res.Code, res.Body.String())
		}
	}
	data, e := root.ReadFile("Roms/GBA/Game.gba")
	if e != nil || string(data) != "original" {
		t.Fatal(e, string(data))
	}
}
