package storage

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
)

// LocalFileStorage is the offline file storage adapter.
// Files are stored under a configured root directory with a randomised name to
// avoid name collisions and traversal attacks.
type LocalFileStorage struct {
	RootDir      string
	MaxBytes     int64
	AllowedTypes map[string]struct{}
}

func NewLocalFileStorage(rootDir string, maxBytes int64, allowedTypes []string) (*LocalFileStorage, error) {
	if rootDir == "" {
		return nil, fmt.Errorf("storage: root dir required")
	}
	if maxBytes <= 0 {
		return nil, fmt.Errorf("storage: max bytes required")
	}
	if err := os.MkdirAll(rootDir, 0o755); err != nil {
		return nil, fmt.Errorf("storage: mkdir %s: %w", rootDir, err)
	}
	allowed := make(map[string]struct{}, len(allowedTypes))
	for _, t := range allowedTypes {
		t = strings.TrimSpace(strings.ToLower(t))
		if t != "" {
			allowed[t] = struct{}{}
		}
	}
	if len(allowed) == 0 {
		return nil, fmt.Errorf("storage: at least one allowed type required")
	}
	return &LocalFileStorage{
		RootDir:      rootDir,
		MaxBytes:     maxBytes,
		AllowedTypes: allowed,
	}, nil
}

func (s *LocalFileStorage) Validate(filename, mimeType string, size int64) error {
	mt := strings.ToLower(strings.TrimSpace(mimeType))
	if _, ok := s.AllowedTypes[mt]; !ok {
		return fmt.Errorf("storage: mime type %q not allowed", mimeType)
	}
	if filename == "" {
		return fmt.Errorf("storage: filename required")
	}
	if strings.ContainsAny(filename, `/\`) {
		return fmt.Errorf("storage: filename must not contain path separators")
	}
	if size <= 0 {
		return fmt.Errorf("storage: size must be positive")
	}
	if size > s.MaxBytes {
		return fmt.Errorf("storage: size %d exceeds max %d", size, s.MaxBytes)
	}
	return nil
}

func (s *LocalFileStorage) Save(ctx context.Context, filename, mimeType string, data []byte) (string, error) {
	if err := contextErr(ctx); err != nil {
		return "", err
	}
	if err := s.Validate(filename, mimeType, int64(len(data))); err != nil {
		return "", err
	}

	// Generate a random directory + filename to prevent collision and traversal.
	buf := make([]byte, 16)
	if _, err := io.ReadFull(rand.Reader, buf); err != nil {
		return "", fmt.Errorf("storage: rand: %w", err)
	}
	dir1 := hex.EncodeToString(buf[:2])
	dir2 := hex.EncodeToString(buf[2:4])
	base := hex.EncodeToString(buf[4:])
	ext := filepath.Ext(filename)
	if len(ext) > 16 {
		ext = ext[:16]
	}
	relPath := filepath.Join(dir1, dir2, base+ext)
	absPath := filepath.Join(s.RootDir, relPath)

	if err := os.MkdirAll(filepath.Dir(absPath), 0o755); err != nil {
		return "", fmt.Errorf("storage: mkdir: %w", err)
	}
	tmpPath := absPath + ".partial"
	f, err := os.OpenFile(tmpPath, os.O_CREATE|os.O_WRONLY|os.O_EXCL, 0o600)
	if err != nil {
		return "", fmt.Errorf("storage: create file: %w", err)
	}
	committed := false
	defer func() {
		_ = f.Close()
		if !committed {
			_ = os.Remove(tmpPath)
		}
	}()
	if err := writeWithContext(ctx, f, data); err != nil {
		return "", err
	}
	if err := f.Sync(); err != nil {
		return "", fmt.Errorf("storage: sync: %w", err)
	}
	if err := f.Close(); err != nil {
		return "", fmt.Errorf("storage: close: %w", err)
	}
	if err := contextErr(ctx); err != nil {
		return "", err
	}
	if err := os.Rename(tmpPath, absPath); err != nil {
		return "", fmt.Errorf("storage: publish: %w", err)
	}
	committed = true
	return relPath, nil
}

func contextErr(ctx context.Context) error {
	if ctx == nil {
		return fmt.Errorf("storage: nil context")
	}
	select {
	case <-ctx.Done():
		return ctx.Err()
	default:
		return nil
	}
}

func writeWithContext(ctx context.Context, dst io.Writer, data []byte) error {
	const chunkSize = 32 * 1024
	for offset := 0; offset < len(data); {
		if err := contextErr(ctx); err != nil {
			return err
		}
		end := offset + chunkSize
		if end > len(data) {
			end = len(data)
		}
		n, err := dst.Write(data[offset:end])
		if err != nil {
			return fmt.Errorf("storage: write: %w", err)
		}
		if n == 0 {
			return io.ErrShortWrite
		}
		offset += n
	}
	return contextErr(ctx)
}

func (s *LocalFileStorage) Read(ctx context.Context, path string) ([]byte, error) {
	cleaned, err := s.safePath(path)
	if err != nil {
		return nil, err
	}
	return os.ReadFile(cleaned)
}

func (s *LocalFileStorage) Delete(ctx context.Context, path string) error {
	cleaned, err := s.safePath(path)
	if err != nil {
		return err
	}
	if err := os.Remove(cleaned); err != nil && !os.IsNotExist(err) {
		return err
	}
	return nil
}

func (s *LocalFileStorage) safePath(p string) (string, error) {
	cleaned := filepath.Clean(p)
	if strings.Contains(cleaned, "..") {
		return "", fmt.Errorf("storage: path traversal denied")
	}
	abs := filepath.Join(s.RootDir, cleaned)
	// Resolve symlinks virtually by checking prefix.
	absRoot, err := filepath.Abs(s.RootDir)
	if err != nil {
		return "", err
	}
	absResolved, err := filepath.Abs(abs)
	if err != nil {
		return "", err
	}
	if !strings.HasPrefix(absResolved, absRoot) {
		return "", fmt.Errorf("storage: outside root denied")
	}
	return absResolved, nil
}
