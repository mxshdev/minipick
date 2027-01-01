package app

import (
	"fmt"
	"github.com/mxshdev/minipick/libs/domain"
	"io/fs"
	"testing"
	"testing/fstest"
)

func discard(string) {}
func TestScan(t *testing.T) {
	card := fstest.MapFS{
		"Roms/PS/Game [!] (USA).m3u": {Data: []byte("#EXTM3U\r\nDisc 1.chd\nsub\\Disc 2.chd\n")},
		"Roms/PS/Disc 1.chd":         {}, "Roms/PS/sub/Disc 2.chd": {}, "Roms/PS/.hidden/disc.chd": {},
		"Roms/GB/one/Game.gb": {}, "Roms/GB/two/game.GB": {}, "Roms/GB/Imgs/file.gb": {},
		"Roms/GB/Tetris.gb": {}, "Roms/GB/Imgs/Tetris.png": {Data: []byte("custom")},
		"Roms/GB/.sidecar.gb": {}, "Roms/GB/scores.sav": {}, "Roms/OTHER/game.gb": {},
		"Roms/SCUMMVM/Data/abc.target": {}, "Roms/SCUMMVM/Shortcuts/foo.target": {},
	}
	got, e := Run(card, nil, discard)
	if e != nil || got != (Report{Games: 5, Existing: 1, Duplicates: 2, Missing: 2, Unsupported: 1}) {
		t.Fatal(got, e)
	}
	got, e = Run(card, func(g domain.Game) error {
		switch g.Title {
		case "Game [!] (USA)":
			return nil
		case "foo":
			return fs.ErrNotExist
		default:
			t.Fatalf("unexpected %+v", g)
		}
		return nil
	}, discard)
	if e != nil || got.Added != 1 || got.Missing != 1 {
		t.Fatal(got, e)
	}
}
func BenchmarkScan(b *testing.B) {
	card := fstest.MapFS{}
	for i := range 10000 {
		card[fmt.Sprintf("Roms/GBA/%05d.gba", i)] = &fstest.MapFile{}
	}
	b.ResetTimer()
	for b.Loop() {
		if _, err := Run(card, nil, discard); err != nil {
			b.Fatal(err)
		}
	}
}
