//go:build ignore

// Builds subflat for every supported platform into dist/, from any OS:
//
//	go run build.go
package main

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
)

func main() {
	if err := os.MkdirAll("dist", 0o755); err != nil {
		fail(err)
	}
	var names []string
	for _, t := range [][2]string{
		{"windows", "amd64"},
		{"windows", "arm64"},
		{"darwin", "arm64"},
		{"darwin", "amd64"},
		{"linux", "amd64"},
		{"linux", "arm64"},
	} {
		out := fmt.Sprintf("dist/subflat-%s-%s", t[0], t[1])
		if t[0] == "windows" {
			out += ".exe"
		}
		cmd := exec.Command("go", "build", "-trimpath", "-ldflags=-s -w", "-o", out, ".")
		cmd.Env = append(os.Environ(), "GOOS="+t[0], "GOARCH="+t[1], "CGO_ENABLED=0")
		cmd.Stdout, cmd.Stderr = os.Stdout, os.Stderr
		if err := cmd.Run(); err != nil {
			fail(fmt.Errorf("%s: %w", out, err))
		}
		fmt.Println(out)
		names = append(names, filepath.Base(out))
	}
	sort.Strings(names)
	sum, err := os.Create("dist/checksums.txt")
	if err != nil {
		fail(err)
	}
	defer sum.Close()
	for _, name := range names {
		h, err := fileSHA256(filepath.Join("dist", name))
		if err != nil {
			fail(err)
		}
		fmt.Fprintf(sum, "%s  %s\n", h, name)
	}
	fmt.Println("dist/checksums.txt")
}

func fileSHA256(path string) (string, error) {
	f, err := os.Open(path)
	if err != nil {
		return "", err
	}
	defer f.Close()
	h := sha256.New()
	if _, err := io.Copy(h, f); err != nil {
		return "", err
	}
	return hex.EncodeToString(h.Sum(nil)), nil
}

func fail(err error) {
	fmt.Fprintln(os.Stderr, err)
	os.Exit(1)
}
