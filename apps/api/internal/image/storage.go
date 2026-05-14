package image

import (
	"bytes"
	"fmt"
	"io"
	"mime/multipart"
	"os"
	"path"
	"path/filepath"
	"strings"

	"github.com/google/uuid"

	"github.com/socialai/api/internal/config"
)

const maxFileSize = 10 << 20 // 10 MB

var allowedContentTypes = map[string]bool{
	"image/jpeg": true,
	"image/png":  true,
	"image/gif":  true,
	"image/webp": true,
}

// Storage handles file storage operations (Local, S3, MinIO).
type Storage struct {
	cfg   *config.Config
	local *localOps
	s3    *s3Ops
	minio *minioOps
}

// NewStorage creates a new storage instance based on STORAGE_TYPE config.
func NewStorage(cfg *config.Config) (*Storage, error) {
	s := &Storage{cfg: cfg}

	switch cfg.StorageType {
	case "local":
		if err := os.MkdirAll(cfg.UploadDir, 0755); err != nil {
			return nil, fmt.Errorf("create upload dir: %w", err)
		}
		s.local = &localOps{baseDir: cfg.UploadDir}
	case "s3":
		s3c, err := newS3Client(cfg)
		if err != nil {
			return nil, fmt.Errorf("create s3 client: %w", err)
		}
		s.s3 = s3c
	case "minio":
		mc, err := newMinIOClient(cfg)
		if err != nil {
			return nil, fmt.Errorf("create minio client: %w", err)
		}
		s.minio = mc
	default:
		if err := os.MkdirAll(cfg.UploadDir, 0755); err != nil {
			return nil, fmt.Errorf("create upload dir: %w", err)
		}
		s.local = &localOps{baseDir: cfg.UploadDir}
	}

	return s, nil
}

// Save saves a file and returns the filename.
func (s *Storage) Save(r io.Reader, filename string, size int64, contentType string) (string, error) {
	if size > maxFileSize {
		return "", fmt.Errorf("file exceeds %d bytes", maxFileSize)
	}

	switch {
	case s.local != nil:
		return s.local.save(r, filename)
	case s.s3 != nil:
		return s.s3.save(r, filename, size, contentType)
	case s.minio != nil:
		return s.minio.save(r, filename, size, contentType)
	default:
		return "", fmt.Errorf("no storage configured")
	}
}

// Delete removes a file.
func (s *Storage) Delete(filename string) error {
	clean := filepath.Clean(filepath.Base(filename))
	if clean == "" || strings.Contains(filename, "..") {
		return fmt.Errorf("invalid filename")
	}

	switch {
	case s.local != nil:
		return s.local.delete(clean)
	case s.s3 != nil:
		return s.s3.delete(clean)
	case s.minio != nil:
		return s.minio.delete(clean)
	default:
		return fmt.Errorf("no storage configured")
	}
}

// GetURL returns the public URL for a file.
func (s *Storage) GetURL(filename string) string {
	switch {
	case s.local != nil:
		return s.cfg.BaseURL + "/uploads/" + filename
	case s.s3 != nil:
		return s.s3.getURL(filename)
	case s.minio != nil:
		return s.minio.getURL(filename)
	default:
		return ""
	}
}

// GenerateFilename creates a safe unique filename with a defensive userID prefix.
func GenerateFilename(userID, ext string) string {
	prefix := userID
	if len(prefix) < 8 {
		prefix = "anon"
	}
	return fmt.Sprintf("%s_%s.%s", prefix[:8], uuid.NewString(), strings.TrimPrefix(ext, "."))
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

// ─── S3 Storage ────────────────────────────────────────────────────────────────

type s3Ops struct {
	bucket   string
	endpoint string
	region   string
}

func newS3Client(cfg *config.Config) (*s3Ops, error) {
	return &s3Ops{
		bucket:   os.Getenv("S3_BUCKET"),
		endpoint: os.Getenv("S3_ENDPOINT"),
		region:   os.Getenv("S3_REGION"),
	}, nil
}

func (o *s3Ops) save(r io.Reader, filename string, size int64, contentType string) (string, error) {
	_, _, _ = r, size, contentType
	// TODO: implement S3 upload with aws-sdk-go-v2
	return filename, nil
}

func (o *s3Ops) delete(filename string) error {
	// TODO: implement S3 delete
	return nil
}

func (o *s3Ops) getURL(filename string) string {
	return fmt.Sprintf("https://%s.s3.%s.amazonaws.com/%s", o.bucket, o.region, filename)
}

// ─── MinIO Storage ─────────────────────────────────────────────────────────────

type minioOps struct {
	endpoint string
	bucket   string
}

func newMinIOClient(cfg *config.Config) (*minioOps, error) {
	return &minioOps{
		endpoint: os.Getenv("MINIO_ENDPOINT"),
		bucket:   os.Getenv("MINIO_BUCKET"),
	}, nil
}

func (o *minioOps) save(r io.Reader, filename string, size int64, contentType string) (string, error) {
	_, _, _ = r, size, contentType
	// TODO: implement MinIO upload with minio-go
	return filename, nil
}

func (o *minioOps) delete(filename string) error {
	// TODO: implement MinIO delete
	return nil
}

func (o *minioOps) getURL(filename string) string {
	return fmt.Sprintf("%s/%s/%s", o.endpoint, o.bucket, filename)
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

// ValidateFileContent reads a file header and validates magic bytes match content type.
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

// ParseFileHeader extracts content type and extension from a multipart file header.
func ParseFileHeader(header *multipart.FileHeader) (contentType, ext string) {
	contentType = header.Header.Get("Content-Type")
	ext = strings.ToLower(path.Ext(header.Filename))
	return
}
