package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"net/http"
	"os"
	"path"
	"strings"
	"time"
)

const maxProfile = 1 << 20

type profile struct {
	Schema   int
	Settings *prefs
}

func encodeProfile(p prefs) ([]byte, error) {
	data, e := json.MarshalIndent(profile{1, &p}, "", "  ")
	if e == nil && len(data) > maxProfile {
		e = errors.New("profile too large")
	}
	return data, e
}
func parseProfile(data []byte) (prefs, error) {
	invalid := errors.New("invalid MiniPick profile")
	if len(data) > maxProfile {
		return prefs{}, invalid
	}
	d := json.NewDecoder(bytes.NewReader(data))
	d.DisallowUnknownFields()
	var v profile
	if d.Decode(&v) != nil || d.Decode(new(json.RawMessage)) != io.EOF || v.Schema != 1 || v.Settings == nil {
		return prefs{}, invalid
	}
	p := *v.Settings
	if p.Theme < 0 || p.Theme >= len(palettes) || p.Stars == nil || len(p.Recent) > 50 || len(p.Stars) > 10000 {
		return prefs{}, invalid
	}
	valid := func(s string) bool {
		return len(s) < 1024 && fs.ValidPath(s) && strings.HasPrefix(s, "Roms/") && !strings.ContainsAny(s, "\r\n\x00")
	}
	if p.Last != "" && !valid(p.Last) {
		return prefs{}, invalid
	}
	for _, id := range p.Recent {
		if !valid(id) {
			return prefs{}, invalid
		}
	}
	for id, star := range p.Stars {
		if !valid(id) || !star {
			return prefs{}, invalid
		}
	}
	return p, nil
}
func transferProfile(token string, export []byte, pending chan<- prefs) http.Handler {
	route := "/" + token
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		w.Header().Set("Content-Security-Policy", "default-src 'none'; style-src 'unsafe-inline'; form-action 'self'; frame-ancestors 'none'")
		switch {
		case r.Method == "GET" && r.URL.Path == route+"/settings.json":
			w.Header().Set("Content-Type", "application/json")
			w.Header().Set("Content-Disposition", "attachment; filename=minipick.json")
			_, _ = w.Write(export)
		case r.Method == "GET" && r.URL.Path == route:
			w.Header().Set("Content-Type", "text/html; charset=utf-8")
			_, _ = fmt.Fprintf(w, `<!doctype html><meta name="viewport" content="width=device-width,initial-scale=1"><title>MiniPick settings</title><style>body{background:#10171f;color:#f4f6ec;max-width:480px;margin:10vh auto;padding:20px;font:18px/1.6 system-ui}a,h1{color:#b4f77c}button,input{font:inherit;display:block;margin:20px 0;max-width:100%%}button{background:#b4f77c;padding:16px;border:0;border-radius:12px}</style><h1>MiniPick settings</h1><a href="%s/settings.json">Download current settings</a><p>Includes favorites and recent game paths. Save a copy before importing.</p><form method=post enctype=multipart/form-data><input type=file name=profile accept=".json" required><button>Send for approval</button></form>`, route)
		case r.Method == "POST" && r.URL.Path == route:
			r.Body = http.MaxBytesReader(w, r.Body, maxProfile+8192)
			form, e := r.MultipartReader()
			if e != nil {
				http.Error(w, "Invalid form", 400)
				return
			}
			part, e := form.NextPart()
			if e != nil || part.FormName() != "profile" {
				http.Error(w, "Choose a profile", 400)
				return
			}
			b, e := io.ReadAll(io.LimitReader(part, maxProfile+1))
			if e != nil {
				http.Error(w, "Transfer interrupted", 400)
				return
			}
			p, e := parseProfile(b)
			if e != nil {
				http.Error(w, e.Error(), 400)
				return
			}
			select {
			case pending <- p:
				_, _ = io.WriteString(w, "Close the receiver and confirm on your Mini Plus.")
			default:
				http.Error(w, "Already pending", http.StatusConflict)
			}
		default:
			http.NotFound(w, r)
		}
	})
}

func (m *model) settings() error {
	data, e := encodeProfile(m.prefs)
	if e != nil {
		return e
	}
	var next prefs
	switch prompt("MiniPick settings", "Favorites, recent paths and preferences.\nGame saves are backed up separately.", "Export to SD", "Import from SD", "Transfer via Wi-Fi", "Cancel") {
	case 0:
		folder := sd + "/Backups/MiniPick"
		if e = os.MkdirAll(folder, 0755); e != nil {
			return e
		}
		file := path.Join(folder, time.Now().Format("20060102-150405")+".json")
		f, e := os.OpenFile(file, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
		if e != nil {
			return e
		}
		_, e = f.Write(data)
		if e = errors.Join(e, f.Sync(), f.Close()); e != nil {
			return e
		}
		m.Notice = "Saved in Backups/MiniPick"
		return nil
	case 1:
		f, e := os.Open(sd + "/Backups/MiniPick/import.json")
		if e != nil {
			return errors.New("use Backups/MiniPick/import.json")
		}
		defer f.Close()
		b, e := io.ReadAll(io.LimitReader(f, maxProfile+1))
		if e != nil {
			return e
		}
		next, e = parseProfile(b)
		if e != nil {
			return e
		}
	case 2:
		pending := make(chan prefs, 1)
		if e = serveLAN(func(token string) http.Handler { return transferProfile(token, data, pending) }); e != nil {
			return e
		}
		select {
		case next = <-pending:
		default:
			return nil
		}
	default:
		return nil
	}
	if prompt("Apply profile?", fmt.Sprintf("%s / %d favorites / %d recent\nReplaces current MiniPick preferences.", palettes[next.Theme].Name, len(next.Stars), len(next.Recent)), "Cancel", "Apply") != 1 {
		return nil
	}
	if e = savePrefs(dir, m.prefs); e != nil {
		return e
	}
	if e = savePrefs(dir, next); e != nil {
		return e
	}
	m.prefs = next
	m.Tab = 0
	m.Filter = ""
	m.Query = ""
	m.refresh()
	m.Notice = "Imported. Previous settings in library.bak"
	return nil
}
