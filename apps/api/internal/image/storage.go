package image

import (
	"bytes"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/google/uuid"

	"github.com/socialai/api/internal/config"
)

// ─── Image Type Constants ──────────────────────────────────────────────────────

const MaxFileSize = 10 << 20 // 10 MB

var AllowedContentTypes = map[string]bool{
	"image/jpeg": true,
	"image/png":  true,
	"image/gif":  true,
	"image/webp": true,
}

var ExtByContentType = map[string]string{
	"image/jpeg": ".jpg",
	"image/png":  ".png",
	"image/gif":  ".gif",
	"image/webp": ".webp",
}

// ─── Storage ───────────────────────────────────────────────────────────────────

type Storage struct {
	cfg   *config.Config
	local *localOps
}

func NewStorage(cfg *config.Config) (*Storage, error) {
	if err := os.MkdirAll(cfg.UploadDir, 0755); err != nil {
		return nil, fmt.Errorf("create upload dir: %w", err)
	}
	return &Storage{
		cfg:   cfg,
		local: &localOps{baseDir: cfg.UploadDir},
	}, nil
}

func (s *Storage) Save(r io.Reader, filename string, size int64) (string, error) {
	if size > MaxFileSize {
		return "", fmt.Errorf("file exceeds %d bytes", MaxFileSize)
	}
	return s.local.save(r, filename)
}

func (s *Storage) Delete(filename string) error {
	if err := validateFilename(filename); err != nil {
		return err
	}
	return s.local.delete(filename)
}

func (s *Storage) GetURL(filename string) string {
	return s.cfg.BaseURL + "/uploads/" + filename
}

func GenerateFilename(userID, ext string) string {
	prefix := userID
	if len(prefix) < 8 {
		prefix = "anon"
	}
	return fmt.Sprintf("%s_%s.%s", prefix[:8], uuid.NewString(), strings.TrimPrefix(ext, "."))
}

func validateFilename(filename string) error {
	clean := filepath.Clean(filepath.Base(filename))
	if clean == "" || strings.Contains(filename, "..") {
		return fmt.Errorf("invalid filename")
	}
	return nil
}

// ─── Local Storage ─────────────────────────────────────────────────────────────

type localOps struct {
	baseDir string
}

func (o *localOps) save(r io.Reader, filename string) (string, error) {
	fpath := filepath.Join(o.baseDir, filename)
	f, err := os.Create(fpath)
	if err != nil {
		return "", fmt.Errorf("create file: %w", err)
	}
	defer f.Close()

	if _, err := io.Copy(f, r); err != nil {
		os.Remove(fpath)
		return "", fmt.Errorf("write file: %w", err)
	}
	return filename, nil
}

func (o *localOps) delete(filename string) error {
	fpath := filepath.Join(o.baseDir, filename)
	clean := filepath.Clean(fpath)
	if !strings.HasPrefix(clean, filepath.Clean(o.baseDir)) {
		return fmt.Errorf("path traversal detected")
	}
	return os.Remove(clean)
}

// ─── Magic Bytes Validation ────────────────────────────────────────────────────

func detectMagicBytes(data []byte) string {
	switch {
	case bytes.HasPrefix(data, []byte{0xFF, 0xD8, 0xFF}):
		return "image/jpeg"
	case bytes.HasPrefix(data, []byte{0x89, 0x50, 0x4E, 0x47, 0x0D, 0x0A, 0x1A, 0x0A}):
		return "image/png"
	case bytes.HasPrefix(data, []byte{0x47, 0x49, 0x46, 0x38}):
		return "image/gif"
	case bytes.HasPrefix(data, []byte{0x52, 0x49, 0x46, 0x46}) &&
		bytes.HasPrefix(data[8:], []byte{0x57, 0x45, 0x42, 0x50}):
		return "image/webp"
	}
	return ""
}

func ValidateFileContent(data []byte, contentType string) error {
	if len(data) < 12 {
		return fmt.Errorf("file too small")
	}

	detected := detectMagicBytes(data)
	if detected == "" {
		return fmt.Errorf("unrecognized file type")
	}
	if detected != contentType {
		return fmt.Errorf("content type mismatch: expected %s, got %s", contentType, detected)
	}
	return nil
}
