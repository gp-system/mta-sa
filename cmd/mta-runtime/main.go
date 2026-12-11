// Command mta-runtime installs the native transport required by mta-sa.
package main

import (
	_ "embed"
	"encoding/json"
	"flag"
	"fmt"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
)

//go:embed install.sh
var installer string

//go:embed marker.cpp.txt
var marker []byte

func main() {
	dir := flag.String("dir", ".", "project directory in which to create runtime/")
	force := flag.Bool("force", false, "replace existing runtime libraries")
	flag.Parse()
	if flag.NArg() != 0 {
		fail(fmt.Errorf("unexpected arguments"))
	}
	if runtime.GOOS != "linux" {
		fail(fmt.Errorf("only Linux is supported"))
	}
	target, err := filepath.Abs(*dir)
	if err != nil {
		fail(err)
	}
	info, err := os.Stat(target)
	if err != nil {
		fail(err)
	}
	if !info.IsDir() {
		fail(fmt.Errorf("%s is not a directory", target))
	}
	if !*force {
		for _, name := range []string{"net-neon.so", "NetModuleWrapper-neon.so"} {
			p := filepath.Join(target, "runtime", name)
			if _, err := os.Lstat(p); err == nil {
				fail(fmt.Errorf("%s exists; use -force to replace it", p))
			} else if !os.IsNotExist(err) {
				fail(err)
			}
		}
	}
	arch := "x64"
	if runtime.GOARCH == "arm64" {
		arch = "arm64"
	} else if runtime.GOARCH != "amd64" {
		fail(fmt.Errorf("unsupported architecture: %s", runtime.GOARCH))
	}
	resp, err := http.Get("https://api.github.com/repos/Dryxio/san-andreas-online/releases/latest")
	if err != nil {
		fail(err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		fail(fmt.Errorf("release API: %s", resp.Status))
	}
	var release struct {
		Tag    string `json:"tag_name"`
		Assets []struct {
			Name   string `json:"name"`
			Digest string `json:"digest"`
			URL    string `json:"browser_download_url"`
		} `json:"assets"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&release); err != nil {
		fail(err)
	}
	var url, digest string
	for _, asset := range release.Assets {
		if asset.Name == "MTA-Neon-Linux-Server-"+arch+".tar.gz" {
			url, digest = asset.URL, strings.TrimPrefix(asset.Digest, "sha256:")
			if !strings.HasPrefix(asset.Digest, "sha256:") {
				digest = ""
			}
			break
		}
	}
	if !strings.HasPrefix(url, "https://github.com/Dryxio/san-andreas-online/releases/download/") || len(digest) != 64 {
		fail(fmt.Errorf("latest SA:O release %s has no verified Linux %s archive", release.Tag, arch))
	}
	fmt.Fprintf(os.Stderr, "Installing San Andreas Online release %s\n", release.Tag)
	tmp, err := os.MkdirTemp("", "mta-runtime-*")
	if err != nil {
		fail(err)
	}
	defer os.RemoveAll(tmp)
	markerPath := filepath.Join(tmp, "marker.cpp")
	if err := os.WriteFile(markerPath, marker, 0600); err != nil {
		fail(err)
	}
	cmd := exec.Command("sh", "-c", installer)
	cmd.Dir = target
	cmd.Env = append(os.Environ(), "MARKER_SOURCE="+markerPath, "SAO_URL="+url, "SAO_SHA="+digest, "SAO_RELEASE="+release.Tag)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	cmd.Stdin = os.Stdin
	if err := cmd.Run(); err != nil {
		fail(err)
	}
}
func fail(err error) { fmt.Fprintln(os.Stderr, "mta-runtime:", err); os.Exit(1) }
