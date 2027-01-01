package main

import (
	"bytes"
	"fmt"
	"image/png"
	"io"
	"math"
	"os"
	"path"
	"strings"
	"sync"
)

type palette struct{ Name, Bg, Panel, Accent, Text, Muted, Sky, Hill string }

var palettes = []palette{
	{"Mint", "10171f", "1c2935", "b4f77c", "f4f6ec", "9eb2bd", "415486", "728dd1"},
	{"Dusk", "1d1527", "33253e", "ffab84", "fff1de", "ceaccd", "774875", "e87b79"},
	{"Ice", "101827", "1f3048", "74dafa", "eefaff", "a1b6d4", "295580", "439db6"},
}

type canvas struct {
	io.Writer
	palette
}

func (c canvas) rect(x, y, w, h int, color string) {
	fmt.Fprintf(c.Writer, "R %d %d %d %d %s .\n", x, y, w, h, color)
}
func (c canvas) text(x, y, w, size int, color, s string) {
	s = strings.Map(func(r rune) rune {
		if r < 32 {
			return ' '
		}
		return r
	}, s)
	if len(s) > 1024 {
		s = s[:1024]
	}
	if s != "" {
		fmt.Fprintf(c.Writer, "T %d %d %d %d %s %s\n", x, y, w, size, color, s)
	}
}
func (c canvas) mark(x, y, k int) {
	for j, row := range []string{"11111110", "10000111", "10100111", "11111111", "11011011", "10000011", "11011011", "11111111"} {
		for i, ch := range row {
			if ch == '1' {
				c.rect(x+i*k, y+j*k, k, k, c.Accent)
			}
		}
	}
}
func (c canvas) poster(g entry, shots bool) {
	const x, y = 388, 123
	const w, h = 228, 260
	c.rect(x, y, w, h, c.Panel)
	art := g.Art
	if shots {
		art = strings.Replace(art, "/Imgs/", "/Snaps/", 1)
	}
	if f, err := os.Open(art); err == nil {
		cfg, e := png.DecodeConfig(f)
		f.Close()
		if e == nil && cfg.Width <= 2000 && cfg.Height <= 2000 && cfg.Width*cfg.Height <= 1600000 {
			fmt.Fprintf(c.Writer, "I %d %d %d %d 000000 %s\n", x, y, w, h, art)
			return
		}
	}
	_, _ = c.Write(landscapes[c.Name]())
	c.text(x+61, y+207, 160, 27, c.Text, g.System)
}

// Missing covers reuse the same pixel art for every game in a palette.
var landscapes = func() map[string]func() []byte {
	cache := map[string]func() []byte{}
	for _, p := range palettes {
		cache[p.Name] = sync.OnceValue(func() []byte {
			var frame bytes.Buffer
			c := canvas{&frame, p}
			const x, y, w, h = 388, 123, 228, 260
			c.rect(x, y, w, h, c.Sky)
			for i := range 31 {
				c.rect(x+(i*71+13)%224, y+8+(i*i*7)%97, 2, 2, c.Text)
			}
			for i := -8; i <= 8; i++ {
				r := int(math.Sqrt(float64(65 - i*i)))
				c.rect(x+155-r*4, y+84+i*4, r*8, 4, c.Accent)
			}
			for i := range 57 {
				a := int(6*math.Sin(float64(i)/7) + 3*math.Cos(float64(i)/3))
				b := int(5 * math.Sin(float64(i)/9+2))
				c.rect(x+i*4, y+132+a*4, 4, 128-a*4, c.Hill)
				c.rect(x+i*4, y+168+b*4, 4, 92-b*4, c.Panel)
			}
			for _, j := range []int{12, 35, 46, 190, 208} {
				for i := range 7 {
					c.rect(x+j-i*2, y+134+i*6, 4+i*4, 6, c.Bg)
				}
				c.rect(x+j, y+176, 4, 22, c.Bg)
			}
			c.rect(x, y+192, w, 68, c.Bg)
			c.mark(x+14, y+211, 4)

			return frame.Bytes()
		})
	}
	return cache
}()

type tool struct{ action, label string }

func (m *model) tools() []tool {
	return []tool{
		{"search", "Find a game"},
		{"filter", "System   /   " + defaultText(m.Filter, "All")},
		{"shuffle", "Shuffle library"},
		{"sync", "Sync covers"},
		{"receive", "Receive games via Wi-Fi"},
		{"profile", "Transfer settings"},
		{"theme", "Palette   /   " + palettes[m.Theme].Name},
		{"large", "Text   /   " + choose(m.Large, "Large", "Regular")},
		{"art", "Artwork   /   " + choose(m.Shots, "Snapshots", "Covers")},
		{"backup", "Back up saves and settings"},
		{"packages", "Manage systems and apps"},
		{"update", "Updates   /   v" + version},
		{"os-update", "RedOnion system update"},
		{"home", "Home   /   " + choose(m.Home, "MiniPick", "RedOnion")},
		{"exit", "Back to RedOnion"},
	}
}
func choose(b bool, a, c string) string {
	if b {
		return a
	}
	return c
}
func defaultText(a, b string) string { return choose(a != "", a, b) }
func (m *model) draw(w io.Writer) {
	c := canvas{w, palettes[m.Theme]}
	c.rect(0, 0, 640, 480, c.Bg)
	c.mark(24, 18, 4)
	c.text(67, 13, 145, 28, c.Text, "MiniPick")
	c.text(381, 20, 234, 17, c.Muted, defaultText(m.Query, defaultText(m.Filter, "ALL SYSTEMS")))
	for i, s := range []string{"Library", "Saved", "Recent", "Tools"} {
		color := c.Muted
		if m.Tab == i {
			color = c.Accent
			c.rect(24+i*150, 103, 138, 4, color)
		}
		c.text(24+i*150, 63, 136, 23, color, s)
	}
	size, n := 21, 6
	if m.Large {
		size, n = 26, 5
	}
	stride := 300 / n
	count := len(m.Rows)
	if m.Tab == 3 {
		count = len(m.tools())
	}
	first := max(0, min(m.Pos-n/2, count-n))
	for i := first; i < min(count, first+n); i++ {
		y := 120 + (i-first)*stride
		color := c.Text
		width := 348
		if m.Tab == 3 {
			width = 592
		}
		if i == m.Pos {
			c.rect(24, y, width, stride-5, c.Accent)
			color = c.Bg
		}
		var name string
		if m.Tab == 3 {
			name = m.tools()[i].label
		} else {
			g := m.Rows[i]
			name = g.Name
			if m.Stars[g.File] {
				name = "★ " + name
			}
		}
		c.text(36, y+(stride-size)/2-6, width-22, size, color, name)
	}
	help := "A Play    X Save    Y Find    SELECT Online    START Tools"
	if m.Tab == 3 {
		help = "A  Select     B  Library     L / R  Jump"
	}
	if count == 0 {
		c.text(24, 161, 595, 26, c.Text, []string{"No matching games", "Press X on a game to save it", "Your next game will appear here"}[m.Tab])
		c.text(24, 211, 590, 19, c.Muted, "Start opens Tools. Add systems or receive games.")
	}
	if m.Tab != 3 && count > 0 {
		g := m.Rows[m.Pos]
		c.poster(g, m.Shots)
		c.text(388, 388, 228, 16, c.Muted, fmt.Sprintf("%s   ·   %d / %d", g.System, m.Pos+1, count))
		if m.Stars[g.File] {
			help = strings.Replace(help, "Save", "Unsave", 1)
		}
		if m.Notice == "" && path.Dir(g.File) != "Roms/"+g.System {
			help = path.Dir(g.File)
		}
	}
	c.rect(0, 430, 640, 50, c.Panel)
	c.text(24, 441, 598, 19, c.Text, defaultText(m.Notice, help))
	fmt.Fprintln(w, "F")
}
