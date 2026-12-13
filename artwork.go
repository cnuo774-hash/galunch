package main

import (
	"bytes"
	"context"
	"crypto/rand"
	"errors"
	"image"
	"image/jpeg"
	_ "image/png"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"time"

	"github.com/wailsapp/wails/v2/pkg/runtime"
	"golang.org/x/image/draw"
	_ "golang.org/x/image/webp"
)

// The original image is named after the library ID. Custom images get a new
// name on every edit so previews and WebKit's image cache can share the URL.
var artworkName = regexp.MustCompile(`^(custom-)?[A-Z2-7]{26}\.jpg$`)

type artworkPreview struct {
	name string
	data []byte
}

type artworkChoice struct {
	name string
	x, y int
}

func (a *App) artworkDir() string {
	return filepath.Join(filepath.Dir(a.path), "artwork")
}

func (a *App) availableArtwork(name string) string {
	if artworkName.MatchString(name) {
		if file, err := os.Lstat(filepath.Join(a.artworkDir(), name)); err == nil && file.Mode().IsRegular() {
			return name
		}
	}
	return ""
}

func (a *App) serveArtwork(w http.ResponseWriter, r *http.Request) {
	name, ok := strings.CutPrefix(r.URL.Path, "/artwork/")
	if !ok || r.Method != http.MethodGet || !artworkName.MatchString(name) {
		http.NotFound(w, r)
		return
	}
	a.mu.Lock()
	preview := a.preview
	dir := a.artworkDir()
	a.mu.Unlock()
	w.Header().Set("Content-Type", "image/jpeg")
	if preview.name == name {
		http.ServeContent(w, r, name, time.Time{}, bytes.NewReader(preview.data))
		return
	}
	file, err := os.OpenInRoot(dir, name)
	if err != nil {
		http.NotFound(w, r)
		return
	}
	defer file.Close()
	http.ServeContent(w, r, name, time.Time{}, file)
}

func (a *App) PickArtwork() (string, error) {
	formats := "*.jpg;*.jpeg;*.png;*.webp"
	if !nativeWindows {
		formats += ";*.heic;*.heif"
	}
	path, err := runtime.OpenFileDialog(a.ctx, runtime.OpenDialogOptions{
		Title: "选择游戏插画",
		Filters: []runtime.FileFilter{
			{DisplayName: "图片", Pattern: formats},
		},
	})
	if err != nil || path == "" {
		return "", err
	}
	data, err := prepareArtwork(a.ctx, path)
	if err != nil {
		return "", err
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	a.preview = artworkPreview{name: "custom-" + rand.Text() + ".jpg", data: data}
	return a.preview.name, nil
}

func prepareArtwork(ctx context.Context, path string) ([]byte, error) {
	if nativeWindows {
		return convertArtwork(path)
	}
	dir, err := os.MkdirTemp("", "galunch-artwork-")
	if err != nil {
		return nil, err
	}
	defer os.RemoveAll(dir)
	output := filepath.Join(dir, "preview.jpg")
	ctx, cancel := context.WithTimeout(ctx, 15*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, "/usr/bin/sips", "-s", "format", "jpeg", "-s", "formatOptions", "92",
		"-Z", "2560", path, "--out", output)
	if err := cmd.Run(); err != nil {
		return nil, errors.New("无法读取图片，请选择 JPG、PNG、WebP 或 HEIC 文件")
	}
	data, err := os.ReadFile(output)
	if err != nil {
		return nil, errors.New("无法生成插画预览")
	}
	if _, err := jpeg.DecodeConfig(bytes.NewReader(data)); err != nil {
		return nil, errors.New("无法识别图片格式")
	}
	return data, nil
}

// Decode the common cover formats without depending on macOS ImageIO.
func convertArtwork(path string) ([]byte, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer file.Close()
	cfg, _, err := image.DecodeConfig(file)
	if err != nil || cfg.Width < 1 || cfg.Height < 1 {
		return nil, errors.New("无法读取图片，请选择 JPG、PNG 或 WebP 文件")
	}
	if cfg.Width > 64_000_000/cfg.Height {
		return nil, errors.New("图片尺寸过大，请选择不超过 6400 万像素的图片")
	}
	if _, err := file.Seek(0, 0); err != nil {
		return nil, err
	}
	src, _, err := image.Decode(file)
	if err != nil {
		return nil, errors.New("无法解码图片，请检查图片文件")
	}
	w, h := src.Bounds().Dx(), src.Bounds().Dy()
	if longest := max(w, h); longest > 2560 {
		size := image.Rect(0, 0, max(1, w*2560/longest), max(1, h*2560/longest))
		resized := image.NewRGBA(size)
		draw.BiLinear.Scale(resized, size, src, src.Bounds(), draw.Src, nil)
		src = resized
	}
	var buf bytes.Buffer
	if err := jpeg.Encode(&buf, src, &jpeg.Options{Quality: 92}); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

func (a *App) DiscardArtwork() {
	a.mu.Lock()
	defer a.mu.Unlock()
	a.preview = artworkPreview{}
}

// Write the new file before switching the library reference. Keep the previous
// image intact if either the image write or the library save fails.
func (a *App) saveArtwork(next libraryData, index int, choice artworkChoice) error {
	game := &next.Games[index]
	previous := game.Artwork
	replacing := choice.name != "" && choice.name != previous
	if replacing {
		if a.preview.name != choice.name {
			return errors.New("插画预览已失效，请重新选择图片")
		}
		dir := a.artworkDir()
		if err := os.MkdirAll(dir, 0700); err != nil {
			return err
		}
		path := filepath.Join(dir, choice.name)
		if err := os.WriteFile(path, a.preview.data, 0600); err != nil {
			os.Remove(path)
			return err
		}
	}
	game.Artwork = choice.name
	game.ArtworkX = min(50, max(-50, choice.x))
	game.ArtworkY = min(70, max(-30, choice.y))
	if err := a.save(next); err != nil {
		if replacing {
			os.Remove(filepath.Join(a.artworkDir(), choice.name))
		}
		return err
	}
	a.preview = artworkPreview{}
	if previous != choice.name && strings.HasPrefix(previous, "custom-") && artworkName.MatchString(previous) {
		os.Remove(filepath.Join(a.artworkDir(), previous))
	}
	return nil
}
