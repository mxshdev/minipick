// Tool-build composes a local SD archive without distributing third-party binaries.
package main

import (
	"archive/zip"
	"crypto/sha256"
	"fmt"
	"io"
	"os"
	"os/exec"
	"strings"
)

const version = "RedOnion-v4.6.1-20261223-1d70a6f8"
const baseURL = "https://github.com/Amiga500/Onion/releases/download/" + version + "/" + version + ".zip"

func script(source, digest string) []byte {
	file := ".scratch/sdk/system/static/" + source
	verify(file, digest)
	data, e := os.ReadFile(file)
	check(e)
	return data
}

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
	cmd := exec.Command("sh", "platform/tool-build/display.sh")
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	check(cmd.Run())
	source, e := zip.OpenReader(base)
	check(e)
	defer source.Close()
	name := "dist/MiniPick.zip"
	lite := os.Getenv("PROFILE") == "lite"
	if lite {
		name = "dist/MiniPick-lite.zip"
	}
	pocket := os.Getenv("PROFILE") == "pocket"
	prefix := "MiniPick/"
	if pocket {
		name = "dist/MiniPick-pocket.zip"
		prefix = "App/MiniPick/"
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
	if !pocket {
		apply := exec.Command("sh", "platform/tool-build/system.sh")
		apply.Stderr = os.Stderr
		check(apply.Run())
		runtime := script("build/.tmp_update/runtime.sh", "0d9ed77ca1da50afc96ab73ae5af2394fd1d076918ef2e683031f99b54fe850d")
		add(prefix+"runtime.sh", runtime, 0755)
		patched := 0
		for _, f := range source.File {
			if lite && strings.HasPrefix(f.Name, "Themes/") && strings.HasSuffix(f.Name, ".zip") {
				continue
			}
			if f.Name != "miyoo/app/.tmp_update/install.sh" {
				check(out.Copy(f))
				continue
			}
			add(f.Name, script("dist/"+f.Name, "803c5e49051b1788b52ddb30fee53d7ab561c59deabfc70f724e4184cdadce7f"), 0755)
			patched++
		}
		if patched != 1 {
			panic("installer missing")
		}
	}
	for _, a := range []struct {
		src, dst string
		mode     os.FileMode
	}{
		{"dist/display", "display", 0755},
		{"apps/minipick/icon.png", "icon.png", 0644},
		{"apps/minipick/covers.sh", "covers.sh", 0755},
		{"dist/minipick-arm", "minipick", 0755}, {"apps/minipick/config.json", "config.json", 0644}, {"apps/minipick/launch.sh", "launch.sh", 0755}, {ca, "ca.pem", 0644}, {"LICENSE", "LICENSE", 0644},
	} {
		b, e := os.ReadFile(a.src)
		check(e)
		add(prefix+a.dst, b, a.mode)
	}
	check(out.Close())
	check(file.Close())
	check(os.Rename(name+".part", name))
	fmt.Println(name)
}
