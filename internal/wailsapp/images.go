package wailsapp

import (
	"crypto/rand"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/wailsapp/wails/v3/pkg/application"

	"vanilla.xin/shirashi/internal/paths"
)

const maxClipboardImageBytes = 16 << 20

type SavedMarkdownImage struct {
	Placeholder string `json:"placeholder"`
	PreviewURL  string `json:"preview_url"`
	Alt         string `json:"alt"`
}

func (a *App) SaveClipboardImage(todoID int64, originalName, encoded string) (SavedMarkdownImage, error) {
	data, err := base64.StdEncoding.DecodeString(encoded)
	if err != nil {
		return SavedMarkdownImage{}, errors.New("invalid clipboard image")
	}
	if len(data) == 0 || len(data) > maxClipboardImageBytes {
		return SavedMarkdownImage{}, errors.New("clipboard image must be between 1 byte and 16 MB")
	}
	contentType := http.DetectContentType(data)
	extension := imageExtension(contentType)
	if extension == "" {
		return SavedMarkdownImage{}, fmt.Errorf("unsupported image type %s", contentType)
	}
	dataDir, err := paths.DataDir()
	if err != nil {
		return SavedMarkdownImage{}, err
	}
	category := filepath.Join("images", "drafts", time.Now().Format("2006-01"))
	if todoID > 0 {
		category = filepath.Join("images", "todo", strconv.FormatInt(todoID, 10))
	}
	directory := filepath.Join(dataDir, category)
	if err := os.MkdirAll(directory, 0o755); err != nil {
		return SavedMarkdownImage{}, err
	}
	random := make([]byte, 6)
	if _, err := rand.Read(random); err != nil {
		return SavedMarkdownImage{}, err
	}
	filename := time.Now().Format("20060102-150405.000") + "-" + hex.EncodeToString(random) + extension
	if err := os.WriteFile(filepath.Join(directory, filename), data, 0o600); err != nil {
		return SavedMarkdownImage{}, err
	}
	relative := filepath.ToSlash(filepath.Join(category, filename))
	alt := strings.TrimSpace(strings.TrimSuffix(filepath.Base(originalName), filepath.Ext(originalName)))
	if alt == "" {
		alt = "粘贴的图片"
	}
	return SavedMarkdownImage{
		Placeholder: "{data}/" + relative,
		PreviewURL:  "/shirashi-data/" + strings.Join(escapedPathSegments(relative), "/"),
		Alt:         alt,
	}, nil
}

func imageExtension(contentType string) string {
	switch contentType {
	case "image/png":
		return ".png"
	case "image/jpeg":
		return ".jpg"
	case "image/gif":
		return ".gif"
	case "image/webp":
		return ".webp"
	case "image/bmp":
		return ".bmp"
	default:
		return ""
	}
}

func escapedPathSegments(value string) []string {
	parts := strings.Split(filepath.ToSlash(value), "/")
	for index := range parts {
		parts[index] = url.PathEscape(parts[index])
	}
	return parts
}

func (a *App) OpenImagePreview(source, alt string) error {
	source = strings.TrimSpace(source)
	if !validImagePreviewSource(source) {
		return errors.New("invalid image preview source")
	}
	query := url.Values{"src": []string{source}, "alt": []string{strings.TrimSpace(alt)}}
	openSingletonWindow("image-preview", "图片预览", "/image-preview.html?"+query.Encode(), 900, 680)
	return nil
}

// ToggleImagePreviewFullscreen 切换图片预览的原生全屏状态。
func (a *App) ToggleImagePreviewFullscreen() bool {
	win, ok := application.Get().Window.GetByName("image-preview")
	if !ok {
		return false
	}
	win.SetIgnoreMouseEvents(false)
	if win.IsFullscreen() {
		win.UnFullscreen()
		applySimulatedWindowFrame(win, true)
		return false
	}
	win.Fullscreen()
	return true
}

// ExitImagePreviewFullscreen 供标题栏拖动手势在开始原生拖动前恢复窗口。
func (a *App) ExitImagePreviewFullscreen() bool {
	win, ok := application.Get().Window.GetByName("image-preview")
	if !ok || !win.IsFullscreen() {
		return false
	}
	win.UnFullscreen()
	applySimulatedWindowFrame(win, true)
	return false
}

// IsImagePreviewFullscreen 返回图片预览当前是否处于原生全屏。
func (a *App) IsImagePreviewFullscreen() bool {
	if win, ok := application.Get().Window.GetByName("image-preview"); ok {
		return win.IsFullscreen()
	}
	return false
}

func validImagePreviewSource(source string) bool {
	if strings.HasPrefix(source, "/shirashi-data/images/") {
		return !strings.Contains(source, "..")
	}
	parsed, err := url.Parse(source)
	return err == nil && (parsed.Scheme == "https" || parsed.Scheme == "http") && parsed.Host != ""
}
