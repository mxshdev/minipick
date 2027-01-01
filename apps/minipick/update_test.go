package main

import (
	"bytes"
	"compress/gzip"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"testing"
)

func TestRelease(t *testing.T) {
	var b bytes.Buffer
	gz := gzip.NewWriter(&b)
	_, _ = gz.Write([]byte("fixture"))
	_ = gz.Close()
	payload := fmt.Sprintf(`{"tag_name":"v0.10.0","assets":[{"name":"minipick-arm.gz","browser_download_url":"%sv0.10.0/minipick-arm.gz","size":%d,"digest":"sha256:%x"}]}`, releases, b.Len(), sha256.Sum256(b.Bytes()))
	var r release
	if err := json.Unmarshal([]byte(payload), &r); err != nil {
		t.Fatal(err)
	}
	u := available(r, "0.2.0")
	if u.Tag != "v0.10.0" || available(r, "0.10.0").Tag != "" || newer("1.2.3-beta", "1.0.0") {
		t.Fatal(u)
	}
	dst := filepath.Join(t.TempDir(), "next")
	if e := unpack(bytes.NewReader(b.Bytes()), u, dst); e != nil {
		t.Fatal(e)
	}
	if e := unpack(bytes.NewReader([]byte("oops")), u, dst); e == nil {
		t.Fatal("bad hash")
	}
	if data, e := os.ReadFile(dst); e != nil || string(data) != "fixture" {
		t.Fatal(e)
	}
	r.Assets[0].URL = "https://example.org"
	if available(r, "0.2.0").Tag != "" {
		t.Fatal("untrusted origin")
	}
}
