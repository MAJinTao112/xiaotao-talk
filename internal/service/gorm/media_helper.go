package gorm

import (
	"bytes"
	"crypto/rand"
	"encoding/binary"
	"encoding/hex"
	"errors"
	"fmt"
	"image"
	_ "image/gif"
	_ "image/jpeg"
	_ "image/png"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"unicode/utf8"

	"github.com/gin-gonic/gin"
	"golang.org/x/image/webp"
	"xiaotao-talk/internal/config"
)

const MaxUploadImageBytes = 10 << 20 // 10 MiB

var (
	ErrImageRequired  = errors.New("请选择要上传的图片")
	ErrImageTooLarge  = errors.New("图片大小不能超过 10MB")
	ErrImageBadFormat = errors.New("仅支持 JPG、PNG、GIF、WEBP 格式的图片")
)

type savedImageMeta struct {
	Key         string
	RelPath     string
	AbsPath     string
	ContentType string
	Ext         string
	OrigName    string
	Size        int64
}

func protectedMediaRoot() string {
	staticFileDir := filepath.Clean(config.GetConfig().StaticFilePath)
	parent := filepath.Dir(staticFileDir)
	return filepath.Join(parent, "protected_media")
}

func resolveProtectedMediaPath(relPath string) (string, error) {
	root := protectedMediaRoot()
	cleanRel := filepath.Clean(relPath)
	if strings.HasPrefix(cleanRel, "..") || filepath.IsAbs(cleanRel) {
		return "", errors.New("invalid media path")
	}
	abs := filepath.Join(root, cleanRel)
	relCheck, err := filepath.Rel(root, abs)
	if err != nil || strings.HasPrefix(relCheck, "..") {
		return "", errors.New("media path escapes root")
	}
	return abs, nil
}

// detectAndValidateImageFormat inspects raw image bytes (not client headers or
// filename extensions) and returns canonical MIME type and short extension.
func detectAndValidateImageFormat(raw []byte) (contentType string, ext string, err error) {
	if len(raw) < 12 {
		return "", "", ErrImageBadFormat
	}
	if bytes.HasPrefix(raw, []byte("RIFF")) && bytes.Equal(raw[8:12], []byte("WEBP")) {
		// Bound the decoded allocation and reject truncated containers or frames.
		const maxWebPPixels = 25_000_000
		if uint64(binary.LittleEndian.Uint32(raw[4:8]))+8 != uint64(len(raw)) {
			return "", "", ErrImageBadFormat
		}
		cfg, err := webp.DecodeConfig(bytes.NewReader(raw))
		if err != nil || cfg.Width <= 0 || cfg.Height <= 0 || cfg.Width > 20000 || cfg.Height > 20000 ||
			int64(cfg.Width)*int64(cfg.Height) > maxWebPPixels {
			return "", "", ErrImageBadFormat
		}
		if _, err := webp.Decode(bytes.NewReader(raw)); err != nil {
			return "", "", ErrImageBadFormat
		}
		return "image/webp", "webp", nil
	}
	cfg, format, decodeErr := image.DecodeConfig(bytes.NewReader(raw))
	if decodeErr != nil || cfg.Width <= 0 || cfg.Height <= 0 || cfg.Width > 20000 || cfg.Height > 20000 {
		return "", "", ErrImageBadFormat
	}
	switch strings.ToLower(format) {
	case "jpeg", "jpg":
		return "image/jpeg", "jpg", nil
	case "png":
		return "image/png", "png", nil
	case "gif":
		return "image/gif", "gif", nil
	default:
		return "", "", ErrImageBadFormat
	}
}

func sanitizeDisplayFileName(orig string, fallbackExt string) string {
	base := filepath.Base(strings.TrimSpace(orig))
	if base == "" || base == "." || base == "/" {
		base = "image." + fallbackExt
	}
	if !utf8.ValidString(base) {
		base = "image." + fallbackExt
	}
	runes := []rune(base)
	if len(runes) > 50 {
		extSuffix := "." + fallbackExt
		keep := 50 - utf8.RuneCountInString(extSuffix)
		if keep < 1 {
			keep = 1
		}
		base = string(runes[:keep]) + extSuffix
	}
	return base
}

func formatHumanBytes(size int64) string {
	switch {
	case size < 1024:
		return fmt.Sprintf("%dB", size)
	case size < 1024*1024:
		return fmt.Sprintf("%.2fKB", float64(size)/1024)
	default:
		return fmt.Sprintf("%.2fMB", float64(size)/(1024*1024))
	}
}

func readAndSaveValidatedImage(c *gin.Context, subDir string, keyPrefix string) (savedImageMeta, error) {
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, MaxUploadImageBytes+(1<<20))
	if err := c.Request.ParseMultipartForm(MaxUploadImageBytes); err != nil {
		var maxErr *http.MaxBytesError
		if errors.As(err, &maxErr) || strings.Contains(strings.ToLower(err.Error()), "request body too large") {
			return savedImageMeta{}, ErrImageTooLarge
		}
		return savedImageMeta{}, ErrImageRequired
	}
	if c.Request.MultipartForm == nil || len(c.Request.MultipartForm.File) == 0 {
		return savedImageMeta{}, ErrImageRequired
	}

	var fieldKey string
	if _, ok := c.Request.MultipartForm.File["file"]; ok {
		fieldKey = "file"
	} else {
		for k := range c.Request.MultipartForm.File {
			fieldKey = k
			break
		}
	}
	file, header, err := c.Request.FormFile(fieldKey)
	if err != nil {
		return savedImageMeta{}, ErrImageRequired
	}
	defer file.Close()

	limited := io.LimitReader(file, MaxUploadImageBytes+1)
	raw, err := io.ReadAll(limited)
	if err != nil {
		var maxErr *http.MaxBytesError
		if errors.As(err, &maxErr) {
			return savedImageMeta{}, ErrImageTooLarge
		}
		return savedImageMeta{}, err
	}
	if len(raw) == 0 {
		return savedImageMeta{}, ErrImageRequired
	}
	if int64(len(raw)) > MaxUploadImageBytes {
		return savedImageMeta{}, ErrImageTooLarge
	}

	contentType, ext, err := detectAndValidateImageFormat(raw)
	if err != nil {
		return savedImageMeta{}, err
	}

	tokenBytes := make([]byte, 12)
	if _, err := rand.Read(tokenBytes); err != nil {
		return savedImageMeta{}, err
	}
	mediaKey := fmt.Sprintf("%s%s.%s", keyPrefix, hex.EncodeToString(tokenBytes), ext)
	relPath := filepath.Join(subDir, mediaKey)
	absPath, err := resolveProtectedMediaPath(relPath)
	if err != nil {
		return savedImageMeta{}, err
	}
	if err := os.MkdirAll(filepath.Dir(absPath), 0o750); err != nil {
		return savedImageMeta{}, err
	}
	if err := os.WriteFile(absPath, raw, 0o640); err != nil {
		return savedImageMeta{}, err
	}

	return savedImageMeta{
		Key:         mediaKey,
		RelPath:     relPath,
		AbsPath:     absPath,
		ContentType: contentType,
		Ext:         ext,
		OrigName:    sanitizeDisplayFileName(header.Filename, ext),
		Size:        int64(len(raw)),
	}, nil
}
