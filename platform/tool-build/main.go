// Tool-build composes a local SD archive without distributing third-party binaries.
package main

import (
	"archive/zip"
	"bytes"
	"crypto/sha256"
	"fmt"
	"io"
	"io/fs"
	"os"
	"os/exec"
	"strings"
)

const version = "RedOnion-v4.6.1-20261223-1d70a6f8"
const baseURL = "https://github.com/Amiga500/Onion/releases/download/" + version + "/" + version + ".zip"
const hook = `
    # MiniPick must move after the fresh installation resets App.
    if [ -d /mnt/SDCARD/MiniPick ] && [ ! -e /mnt/SDCARD/App/MiniPick ]; then
        mv /mnt/SDCARD/MiniPick /mnt/SDCARD/App/MiniPick || exit 1
    fi
`

func check(err error) {
	if err != nil {
		panic(err)
	}
}
func asset(file, url, digest string) {
	if _, err := os.Stat(file); os.IsNotExist(err) {
		cmd := exec.Command("curl", "-fLsS", "--retry", "3", "--proto", "=https", url, "-o", file+".download")
		cmd.Stderr = os.Stderr
		check(cmd.Run())
		verify(file+".download", digest)
		check(os.Rename(file+".download", file))
	}
	verify(file, digest)
}
func verify(file, digest string) {
	f, e := os.Open(file)
	check(e)
	defer f.Close()
	hash := sha256.New()
	_, e = io.Copy(hash, f)
	check(e)
	if fmt.Sprintf("%x", hash.Sum(nil)) != digest {
		panic("checksum mismatch: " + file)
	}
}
func main() {
	check(os.MkdirAll(".scratch/research", 0755))
	base := ".scratch/research/red.zip"
	ca := ".scratch/research/ca.pem"
	asset(base, baseURL, "a8a70c95b8f8d90bb57223b3b27cdc4d1313c8c56a3371011df025ec803d594f")
	asset(ca, "https://curl.se/ca/cacert-2026-12-03.pem", "e356a5219f234da64b8589947e3a6f1ed9fc0906358c8d354d804bf3c0ff2f12")
	source, e := zip.OpenReader(base)
	check(e)
	defer source.Close()
	name := "dist/MiniPick.zip"
	lite := os.Getenv("PROFILE") == "lite"
	if lite {
		name = "dist/MiniPick-lite.zip"
	}
	file, e := os.Create(name + ".part")
	check(e)
	out := zip.NewWriter(file)
	add := func(path string, data []byte, mode os.FileMode) {
		h := zip.FileHeader{Name: path, Method: zip.Deflate}
		h.SetMode(mode)
		w, e := out.CreateHeader(&h)
		check(e)
		_, e = w.Write(data)
		check(e)
	}
	patched := 0
	for _, f := range source.File {
		if lite && strings.HasPrefix(f.Name, "Themes/") && strings.HasSuffix(f.Name, ".zip") {
			continue
		}
		if f.Name != "miyoo/app/.tmp_update/install.sh" {
			check(out.Copy(f))
			continue
		}
		b, e := fs.ReadFile(&source.Reader, f.Name)
		check(e)
		marker := []byte("    install_configs $reset_configs\n")
		if bytes.Count(b, marker) != 1 {
			panic("unexpected installer")
		}
		add(f.Name, bytes.Replace(b, marker, append(marker, hook...), 1), 0755)
		patched++
	}
	if patched != 1 {
		panic("installer missing")
	}
	for _, a := range []struct {
		src, dst string
		mode     os.FileMode
	}{
		{"dist/minipick-arm", "minipick", 0755}, {"apps/minipick/config.json", "config.json", 0644}, {"apps/minipick/launch.sh", "launch.sh", 0755}, {ca, "ca.pem", 0644}, {"LICENSE", "LICENSE", 0644},
	} {
		b, e := os.ReadFile(a.src)
		check(e)
		add("MiniPick/"+a.dst, b, a.mode)
	}
	check(out.Close())
	check(file.Close())
	check(os.Rename(name+".part", name))
	fmt.Println(name)
}
