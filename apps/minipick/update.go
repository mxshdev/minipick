package main

import (
	"bytes"
	"compress/gzip"
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path"
	"strings"
	"time"
)

var version = "0.0.0"

const releases = "https://github.com/mxshdev/minipick/releases/download/"

type release struct {
	Tag               string `json:"tag_name"`
	Draft, Prerelease bool
	Assets            []struct {
		Name, Digest string
		Size         int64
		URL          string `json:"browser_download_url"`
	}
}
type update struct {
	Tag, URL, Digest string
	Size             int64
}

func newer(a, b string) bool {
	parse := func(s string) ([3]uint32, bool) {
		var v [3]uint32
		n, e := fmt.Sscanf(s, "%d.%d.%d", &v[0], &v[1], &v[2])
		return v, n == 3 && e == nil && fmt.Sprintf("%d.%d.%d", v[0], v[1], v[2]) == s
	}
	x, ok := parse(a)
	y, valid := parse(b)
	if !ok || !valid {
		return false
	}
	for i := range x {
		if x[i] != y[i] {
			return x[i] > y[i]
		}
	}
	return false
}
func available(r release, current string) update {
	if r.Draft || r.Prerelease || !strings.HasPrefix(r.Tag, "v") || !newer(r.Tag[1:], current) {
		return update{}
	}
	for _, a := range r.Assets {
		if a.Name == "minipick-arm.gz" && a.URL == releases+r.Tag+"/"+a.Name && a.Size > 0 && a.Size <= 8<<20 && strings.HasPrefix(a.Digest, "sha256:") && len(a.Digest) == 71 {
			return update{r.Tag, a.URL, a.Digest, a.Size}
		}
	}
	return update{}
}
func latest() (update, error) {
	client := http.Client{Timeout: 8 * time.Second}
	resp, e := client.Get("https://api.github.com/repos/mxshdev/minipick/releases/latest")
	if e != nil {
		return update{}, e
	}
	defer func() { _ = resp.Body.Close() }()
	if resp.StatusCode == 404 {
		return update{}, nil
	}
	if resp.StatusCode != 200 {
		return update{}, errors.New(resp.Status)
	}
	var r release
	if e = json.NewDecoder(io.LimitReader(resp.Body, 512<<10)).Decode(&r); e != nil {
		return update{}, e
	}
	return available(r, version), nil
}
func unpack(r io.Reader, u update, dst string) error {
	b, e := io.ReadAll(io.LimitReader(r, u.Size+1))
	if e != nil || int64(len(b)) != u.Size || fmt.Sprintf("sha256:%x", sha256.Sum256(b)) != u.Digest {
		return errors.New("digest mismatch")
	}
	gz, e := gzip.NewReader(bytes.NewReader(b))
	if e != nil {
		return e
	}
	defer func() { _ = gz.Close() }()
	f, e := os.OpenFile(dst, os.O_CREATE|os.O_TRUNC|os.O_WRONLY, 0755)
	if e != nil {
		return e
	}
	n, e := io.Copy(f, io.LimitReader(gz, 16<<20))
	if err := errors.Join(e, f.Sync(), f.Close()); err != nil {
		return err
	}
	if n >= 16<<20 {
		return errors.New("oversized update")
	}
	return nil
}
func install(u update) error {
	client := http.Client{Timeout: 2 * time.Minute}
	resp, e := client.Get(u.URL)
	if e != nil {
		return e
	}
	defer func() { _ = resp.Body.Close() }()
	if resp.StatusCode != 200 {
		return errors.New(resp.Status)
	}
	bin := dir + "/minipick"
	tmp := bin + ".next"
	if e = unpack(resp.Body, u, tmp); e != nil {
		return e
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	out, e := exec.CommandContext(ctx, tmp, "version").Output()
	if e != nil || strings.TrimSpace(string(out)) != u.Tag {
		return errors.New("wrong version")
	}
	src, e := os.Open(bin)
	if e != nil {
		return e
	}
	defer func() { _ = src.Close() }()
	backup, e := os.OpenFile(bin+".previous", os.O_CREATE|os.O_TRUNC|os.O_WRONLY, 0755)
	if e != nil {
		return e
	}
	_, e = io.Copy(backup, src)
	if e = errors.Join(e, backup.Sync(), backup.Close()); e != nil {
		return e
	}
	return os.Rename(tmp, bin)
}
func showUpdate(u update, err error) string {
	if err != nil {
		return "Update unavailable. Check Wi-Fi and date."
	}
	if u.Tag == "" {
		return "No newer compatible release."
	}
	if prompt("MiniPick "+u.Tag, fmt.Sprintf("Update launcher from v%s?\n%.1f MiB from GitHub. Keep power on.", version, float64(u.Size)/(1<<20)), "Install", "Later") != 0 {
		return "Update postponed"
	}
	if install(u) != nil {
		return "Update failed. Current version kept."
	}
	return "Updated. Reopen MiniPick."
}
func autoCheck() <-chan update {
	results := make(chan update, 1)
	go func() {
		stamp := path.Join(dir, "last-check")
		if s, e := os.Stat(stamp); e == nil && time.Since(s.ModTime()) >= 0 && time.Since(s.ModTime()) < 24*time.Hour {
			return
		}
		if wlan() == "" {
			return
		}
		u, e := latest()
		if e == nil {
			_ = os.WriteFile(stamp, nil, 0644)
			if u.Tag != "" {
				results <- u
			}
		}
	}()
	return results
}
