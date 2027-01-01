package main

import (
	"context"
	"crypto/rand"
	"fmt"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path"
	"strings"
	"syscall"
	"time"

	"github.com/mxshdev/minipick/libs/infra"
)

func prompt(title, message string, options ...string) int {
	cmd := exec.Command("prompt", append([]string{"-t", title, "-m", message}, options...)...)
	_ = cmd.Run()
	if cmd.ProcessState == nil {
		return -1
	}
	return cmd.ProcessState.ExitCode()
}
func wlan() string {
	card, err := net.InterfaceByName("wlan0")
	if err != nil {
		return ""
	}
	addrs, _ := card.Addrs()
	for _, a := range addrs {
		if ip, ok := a.(*net.IPNet); ok && ip.IP.To4() != nil && ip.IP.IsPrivate() {
			return ip.IP.String()
		}
	}
	return ""
}
func receive() error {
	root, e := os.OpenRoot(sd)
	if e != nil {
		return e
	}
	defer func() { _ = root.Close() }()
	return serveLAN(func(token string) http.Handler { return infra.Receiver(root, token) })
}
func serveLAN(handler func(string) http.Handler) error {
	ip := wlan()
	if ip == "" {
		return fmt.Errorf("connect to home Wi-Fi in RedOnion")
	}
	ln, e := net.Listen("tcp4", ip+":8080")
	if e != nil {
		return e
	}
	token := rand.Text()[:12]
	server := http.Server{Handler: handler(token), ReadHeaderTimeout: 5 * time.Second, ReadTimeout: 3 * time.Minute, WriteTimeout: 4 * time.Minute, IdleTimeout: 10 * time.Second, MaxHeaderBytes: 8192}
	done := make(chan struct{})
	go func() { defer close(done); _ = server.Serve(ln) }()
	timeout := time.AfterFunc(10*time.Minute, func() { _ = server.Close() })
	defer timeout.Stop()
	prompt("Wi-Fi transfer", "Trusted Wi-Fi only. Open within 10 min:\nhttp://"+ln.Addr().String()+"/"+token+"\nWait for the upload to finish.", "Close receiver")
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if server.Shutdown(ctx) != nil {
		_ = server.Close()
	}
	<-done
	return nil
}
func multiplayer(g entry) error {
	if wlan() == "" {
		return fmt.Errorf("connect to Wi-Fi first")
	}
	raw, e := os.ReadFile(sd + "/.tmp_update/config/netplay_cores.conf")
	if e != nil {
		return e
	}
	for line := range strings.SplitSeq(string(raw), "\n") {
		fields := strings.Split(line, ";")
		if len(fields) < 2 || fields[0] != g.System || fields[1] == "none" {
			continue
		}
		core := path.Join(sd, "RetroArch/.retroarch/cores", fields[1])
		if _, e = os.Stat(core); e != nil {
			return fmt.Errorf("netplay core unavailable")
		}
		choice := prompt("Netplay", "Use identical game and core versions.\nInternet hosting lists your room publicly.", "Host via internet relay", "Host directly", "Open RetroArch to join", "Cancel")
		if choice < 0 || choice > 2 {
			return nil
		}
		cfg := "./.retroarch/netplay_override.cfg"
		if choice == 0 {
			regions := []string{"singapore", "madrid", "saopaulo", "nyc"}
			region := prompt("Relay region", "Choose the nearest shared region.", "Singapore", "Madrid", "Sao Paulo", "New York", "Cancel")
			if region < 0 || region >= len(regions) {
				return nil
			}
			base, err := os.ReadFile(sd + "/RetroArch/.retroarch/netplay_override.cfg")
			if err != nil {
				return err
			}
			cfg = "/tmp/minipick-netplay.cfg"
			opts := fmt.Sprintf("\nnetplay_use_mitm_server = \"true\"\nnetplay_mitm_server = \"%s\"\nnetplay_public_announce = \"true\"\n", regions[region])
			if e = os.WriteFile(cfg, append(base, opts...), 0600); e != nil {
				return e
			}
		}
		args := []string{"retroarch", "--appendconfig=" + cfg}
		if choice != 2 {
			args = append(args, "-H")
		}
		args = append(args, "-L", core, path.Join(sd, g.File))
		if e = os.Chdir(sd + "/RetroArch"); e != nil {
			return e
		}
		return syscall.Exec("./retroarch", args, append(os.Environ(), "HOME="+sd+"/RetroArch", "LD_PRELOAD="+sd+"/miyoo/lib/libpadsp.so"))
	}
	return fmt.Errorf("no netplay profile for %s", g.System)
}
