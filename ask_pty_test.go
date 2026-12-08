//go:build !windows

package main

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"testing"
	"time"

	expect "github.com/Netflix/go-expect"
	"github.com/creack/pty"
)

// PTY QA for the burn track picker (Unix). Netflix/go-expect + creack/pty drive
// a real TTY so huh receives arrow keys. Catches the stdin-scanner race that
// made Enter/arrows look dead (especially on Windows).
func TestBurnPickerPTY(t *testing.T) {
	src := os.Getenv("SUBFLAT_PTY_MKV")
	if src == "" {
		src = "/Users/mathi03/Downloads/Mission.Yozakura.Family.S02E21.Shinzo.the.Bodybuilder.1080p.DSNP.WEB-DL.JPN.AAC2.0.H.264.MSubs-ToonsHub.mkv"
	}
	if _, err := os.Stat(src); err != nil {
		t.Skip("PTY fixture MKV not present")
	}
	if _, err := exec.LookPath("mkvmerge"); err != nil {
		t.Skip("mkvmerge not installed")
	}
	if _, err := findFFmpeg(); err != nil {
		t.Skip(err)
	}

	bin := filepath.Join(t.TempDir(), "subflat")
	if out, err := exec.Command("go", "build", "-o", bin, ".").CombinedOutput(); err != nil {
		t.Fatalf("build: %v\n%s", err, out)
	}

	outDir := t.TempDir()
	console, err := expect.NewConsole(expect.WithDefaultTimeout(45 * time.Second))
	if err != nil {
		t.Fatal(err)
	}
	defer console.Close()
	if err := pty.Setsize(console.Tty(), &pty.Winsize{Rows: 40, Cols: 120}); err != nil {
		t.Fatal(err)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, bin, src, "--burn", "--dry-run", "--lang", "en",
		"--encoder", "x265", "--out", outDir)
	cmd.Env = append(os.Environ(), "NO_COLOR=1", "TERM=xterm-256color")
	cmd.Stdin, cmd.Stdout, cmd.Stderr = console.Tty(), console.Tty(), console.Tty()

	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	donec := make(chan error, 1)
	go func() { donec <- cmd.Wait() }()

	if _, err := console.Expect(expect.Regexp(regexp.MustCompile(`enter submit`))); err != nil {
		_ = cmd.Process.Kill()
		t.Fatalf("wait for picker help: %v", err)
	}
	time.Sleep(200 * time.Millisecond)
	if _, err := console.Send("\x1b[B"); err != nil {
		t.Fatal(err)
	}
	time.Sleep(150 * time.Millisecond)
	if _, err := console.Send("\r"); err != nil {
		t.Fatal(err)
	}
	if _, err := console.Expect(expect.Regexp(regexp.MustCompile(`burning track 3|would write`))); err != nil {
		_ = cmd.Process.Kill()
		t.Fatalf("wait after Enter: %v", err)
	}
	select {
	case err := <-donec:
		if err != nil && ctx.Err() == nil {
			t.Fatalf("process: %v", err)
		}
	case <-time.After(15 * time.Second):
		_ = cmd.Process.Kill()
		t.Fatal("timeout waiting for process exit")
	}
}

func TestPtySmoke(t *testing.T) {
	ptmx, tty, err := pty.Open()
	if err != nil {
		t.Fatal(err)
	}
	defer ptmx.Close()
	defer tty.Close()
	if err := pty.Setsize(ptmx, &pty.Winsize{Rows: 24, Cols: 80}); err != nil {
		t.Fatal(err)
	}
	if _, err := ptmx.Write([]byte("ok\n")); err != nil {
		t.Fatal(err)
	}
	buf := make([]byte, 8)
	n, err := tty.Read(buf)
	if err != nil || string(buf[:n]) != "ok\n" {
		t.Fatalf("pty: %q %v", buf[:n], err)
	}
}
