package main

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"
	"testing/fstest"
)

func TestLibrary(t *testing.T) {
	fs := fstest.MapFS{
		"Emu/PSX/config.json": {Data: []byte(`{"rompath":"../../Roms/PS","launch":"launch.sh","extlist":"chd|m3u"}`)},
		"Roms/PS/A.chd":       {}, "Roms/PS/Game.m3u": {Data: []byte("A.chd")},
		"Roms/PS/.hidden/B.chd": {}, "Roms/PS/sub/Game.chd": {},
		"Roms/PS/miyoogamelist.xml": {Data: []byte(`<gameList><game><path>./Game.m3u</path><name>Игра</name></game></gameList>`)},
	}
	games, err := library(fs)
	if err != nil || len(games) != 2 || games[1].Name != "Игра" {
		t.Fatal(games, err)
	}
	m := model{Games: games, prefs: prefs{Stars: map[string]bool{}}}
	m.refresh()
	m.input(274)
	m.input(304)
	m.input(275)
	if len(m.Rows) != 1 || m.Rows[0].Name != "Игра" {
		t.Fatal(m)
	}
	m.input(304)
	m.input(273)
	m.input(32)
	m.input(13)
	m.input(273)
	if m.input(32) != "exit" {
		t.Error("exit")
	}
	for _, name := range []string{"../bad", "Roms/PS/$(test)", "Roms/PS/a\"", "Roms/PS/\n"} {
		if _, err := command(entry{File: name, Emu: "Emu/PSX/launch.sh"}); err == nil {
			t.Error(name)
		}
	}
}
func TestRecovery(t *testing.T) {
	dir := t.TempDir()
	for _, s := range []string{"first", "second"} {
		if err := savePrefs(dir, prefs{Last: s}); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.WriteFile(filepath.Join(dir, "library.json"), []byte("{"), 0644); err != nil {
		t.Fatal(err)
	}
	if loadPrefs(dir).Last != "first" {
		t.Fatal("backup lost")
	}
}
func TestFrames(t *testing.T) {
	m := model{prefs: prefs{Stars: map[string]bool{}}}
	for i, title := range []string{"Amber Ridge", "Cloud Relay", "Drift Circuit", "Ember Quest", "Frost Signal", "Glass Harbor", "Moon Courier", "Sunset Run"} {
		g := entry{Name: title, File: "Roms/GBA/" + title, System: []string{"GBA", "GB", "SFC", "MD"}[i%4]}
		g.File = "Roms/" + g.System + "/" + title
		m.Games = append(m.Games, g)
		if i%3 == 0 {
			m.Stars[g.File] = true
		}
		if i%2 == 0 {
			m.Recent = append([]string{g.File}, m.Recent...)
		}
	}
	for i, name := range []string{"library", "saved", "recent", "tools", "large", "search"} {
		m.Tab = i % 4
		m.Theme = i % 3
		m.Large = i == 4
		if i == 5 {
			m.Query = "ri"
			m.Tab = 0
		}
		m.refresh()
		if i == 0 {
			m.Pos = 2
		}
		if i == 3 {
			m.Pos = 5
		}
		var frame bytes.Buffer
		m.draw(&frame)
		if !bytes.HasSuffix(frame.Bytes(), []byte("F\n")) {
			t.Fatal(name)
		}
		if dir := os.Getenv("MINIPICK_FRAMES"); dir != "" {
			if err := os.WriteFile(filepath.Join(dir, name+".txt"), frame.Bytes(), 0644); err != nil {
				t.Fatal(err)
			}
		}
	}
}

func BenchmarkFrame(b *testing.B) {
	m := model{Games: []entry{{File: "Roms/GB/Example.gb", Name: "Example", System: "GB"}}}
	m.refresh()
	var frame bytes.Buffer
	for b.Loop() {
		frame.Reset()
		m.draw(&frame)
	}
}
