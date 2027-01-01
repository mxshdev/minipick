package main

import (
	"bytes"
	"mime/multipart"
	"net/http/httptest"
	"testing"
)

func TestProfileTransfer(t *testing.T) {
	p := prefs{Theme: 2, Home: true, Stars: map[string]bool{"Roms/GBA/One.gba": true}}
	data, e := encodeProfile(p)
	if e != nil {
		t.Fatal(e)
	}
	for _, bad := range [][]byte{[]byte("{}"), append(bytes.Clone(data), '!'), bytes.Replace(data, []byte("Roms/GBA"), []byte("Roms/../"), 1), bytes.Replace(data, []byte(`"Theme": 2`), []byte(`"Theme": 30`), 1)} {
		if _, e = parseProfile(bad); e == nil {
			t.Fatal(string(bad))
		}
	}
	pending := make(chan prefs, 1)
	h := transferProfile("secret", data, pending)
	res := httptest.NewRecorder()
	h.ServeHTTP(res, httptest.NewRequest("GET", "/secret/settings.json", nil))
	if !bytes.Equal(res.Body.Bytes(), data) {
		t.Fatal(res.Body.String())
	}
	var body bytes.Buffer
	form := multipart.NewWriter(&body)
	part, e := form.CreateFormFile("profile", "my.json")
	if e != nil {
		t.Fatal(e)
	}
	_, _ = part.Write(data)
	_ = form.Close()
	req := httptest.NewRequest("POST", "/secret", &body)
	req.Header.Set("Content-Type", form.FormDataContentType())
	res = httptest.NewRecorder()
	h.ServeHTTP(res, req)
	if res.Code != 200 || len(pending) != 1 {
		t.Fatal(res.Code, res.Body.String())
	}
	if got := <-pending; got.Theme != 2 || !got.Stars["Roms/GBA/One.gba"] {
		t.Fatal(got)
	}
}
