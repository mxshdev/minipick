package infra

import (
	"fmt"
	"io"
	"net/http"
	"os"
	"path"
	"strings"
	"sync"
)

const uploadLimit = 64 << 20

var cartridges = map[string]string{".gb": "GB", ".gbc": "GBC", ".gba": "GBA", ".nes": "FC", ".sfc": "SFC", ".smc": "SFC", ".md": "MD", ".gg": "GG", ".sms": "MS"}

const page = `<!doctype html><meta name="viewport" content="width=device-width,initial-scale=1"><title>MiniPick • Send</title>
<style>body{background:#10171f;color:#f4f6ec;margin:12vh auto;padding:24px;max-width:480px;font:18px/1.55 system-ui}b{color:#b4f77c}input,button{display:block;padding:18px 0;width:100%;font:inherit}button{background:#b4f77c;border:0;border-radius:12px;font-weight:700;color:#10171f}</style>
<b>MINIPICK / LOCAL</b><h1>Send a game</h1><p>Choose your own cartridge dump. Up to 64 MiB. GB, GBC, GBA, NES, SFC, SMC, MD, GG or SMS. No ZIP files.</p><form method=post enctype=multipart/form-data><input required type=file name=game><button>Send to MiniPick</button></form>`

func Receiver(root *os.Root, token string) http.Handler {
	var lock sync.Mutex
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		w.Header().Set("Content-Security-Policy", "default-src 'none'; style-src 'unsafe-inline'; form-action 'self'; frame-ancestors 'none'")
		if r.URL.Path != "/"+token {
			http.NotFound(w, r)
			return
		}
		if r.Method == "GET" {
			w.Header().Set("Content-Type", "text/html; charset=utf-8")
			_, _ = io.WriteString(w, page)
			return
		}
		if r.Method != "POST" || !lock.TryLock() {
			http.Error(w, "Busy", http.StatusConflict)
			return
		}
		defer lock.Unlock()
		r.Body = http.MaxBytesReader(w, r.Body, uploadLimit+8192)
		form, err := r.MultipartReader()
		if err != nil {
			http.Error(w, "Invalid form", http.StatusBadRequest)
			return
		}
		part, err := form.NextPart()
		if err != nil || part.FormName() != "game" {
			http.Error(w, "Choose a game", http.StatusBadRequest)
			return
		}
		name := part.FileName()
		system, ok := cartridges[strings.ToLower(path.Ext(name))]
		if !ok || len(name) > 160 || strings.HasPrefix(name, ".") || strings.ContainsAny(name, "/\\:\"$\x60\n\r<>|*?") {
			http.Error(w, "Unsupported filename", http.StatusBadRequest)
			return
		}
		folder := "Roms/" + system
		if _, err = root.Stat("Emu/" + system + "/launch.sh"); err != nil {
			http.Error(w, "Enable this system in Package Manager", http.StatusBadRequest)
			return
		}
		if err = root.MkdirAll(folder, 0755); err != nil {
			http.Error(w, "Card unavailable", http.StatusInternalServerError)
			return
		}
		dst := folder + "/" + name
		if _, err = root.Lstat(dst); !os.IsNotExist(err) {
			http.Error(w, "Already on card", http.StatusConflict)
			return
		}
		tmp := folder + "/.incoming-" + token
		f, err := root.OpenFile(tmp, os.O_CREATE|os.O_WRONLY|os.O_EXCL, 0600)
		if err != nil {
			http.Error(w, "Card busy", http.StatusConflict)
			return
		}
		defer func() { _ = root.Remove(tmp) }()
		n, err := io.Copy(f, io.LimitReader(part, uploadLimit+1))
		flush := f.Sync()
		closeErr := f.Close()
		if err != nil || n < 1 || n > uploadLimit || flush != nil || closeErr != nil {
			http.Error(w, "Incomplete upload", http.StatusBadRequest)
			return
		}
		if _, err = root.Lstat(dst); !os.IsNotExist(err) || root.Rename(tmp, dst) != nil {
			http.Error(w, "Cannot save game", http.StatusConflict)
			return
		}
		w.Header().Set("Content-Type", "text/plain; charset=utf-8")
		w.WriteHeader(http.StatusCreated)
		_, _ = fmt.Fprintf(w, "Saved to %s. Go back to send another game, or close the receiver on your Mini Plus.", system)
	})
}
