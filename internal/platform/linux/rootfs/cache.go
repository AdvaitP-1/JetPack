//go:build linux

// Package rootfs provides OCI image pull/unpack and rootfs caching.
package rootfs

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/jetpack-io/jetpack/internal/domain/project"
)

// Cache manages rootfs caching by digest.
type Cache struct {
	cacheDir string
}

// NewCache creates a new rootfs cache.
func NewCache(cacheDir string) (*Cache, error) {
	if err := os.MkdirAll(cacheDir, 0755); err != nil {
		return nil, fmt.Errorf("create cache directory: %w", err)
	}

	return &Cache{cacheDir: cacheDir}, nil
}

// Prepare prepares a rootfs for a project.
// For OCI mode, it pulls and unpacks the image (if not cached).
// For dir mode, it returns the directory path directly.
func (c *Cache) Prepare(ctx context.Context, proj *project.Project) (string, error) {
	switch proj.Rootfs.Mode {
	case project.RootfsModeOCI:
		return c.prepareOCI(ctx, proj)
	case project.RootfsModeDir:
		return c.prepareDir(ctx, proj)
	default:
		return "", fmt.Errorf("unsupported rootfs mode: %s", proj.Rootfs.Mode)
	}
}

// prepareOCI pulls and unpacks an OCI image.
func (c *Cache) prepareOCI(ctx context.Context, proj *project.Project) (string, error) {
	// Compute cache key from image reference + config hash
	configHash, err := proj.ConfigHash()
	if err != nil {
		return "", fmt.Errorf("compute config hash: %w", err)
	}

	imageRef := proj.Rootfs.Image
	cacheKey := computeCacheKey(imageRef, configHash)
	rootfsPath := filepath.Join(c.cacheDir, cacheKey)

	// Check if already cached
	if _, err := os.Stat(rootfsPath); err == nil {
		return rootfsPath, nil
	}

	// Pull and unpack the image
	// For MVP, we'll use a simple implementation with docker or podman CLI
	// Production would use a proper OCI library (e.g., go-containerregistry)
	if err := c.pullAndUnpack(ctx, imageRef, rootfsPath); err != nil {
		return "", fmt.Errorf("pull and unpack image: %w", err)
	}

	return rootfsPath, nil
}

// prepareDir validates and returns a local directory rootfs.
func (c *Cache) prepareDir(ctx context.Context, proj *project.Project) (string, error) {
	dirPath := proj.Rootfs.Dir

	// Validate directory exists
	info, err := os.Stat(dirPath)
	if err != nil {
		return "", fmt.Errorf("stat rootfs directory: %w", err)
	}

	if !info.IsDir() {
		return "", fmt.Errorf("rootfs path is not a directory: %s", dirPath)
	}

	return dirPath, nil
}

// pullAndUnpack pulls an OCI image and unpacks it to a directory.
func (c *Cache) pullAndUnpack(ctx context.Context, imageRef string, destDir string) error {
	// Create temp directory for extraction
	tmpDir := destDir + ".tmp"
	if err := os.MkdirAll(tmpDir, 0755); err != nil {
		return fmt.Errorf("create temp directory: %w", err)
	}
	defer os.RemoveAll(tmpDir)

	// For MVP, we document this limitation and require manual rootfs preparation
	// Production would implement proper OCI image pulling here
	// Options:
	// 1. Use go-containerregistry library
	// 2. Shell out to skopeo
	// 3. Shell out to docker/podman with export
	//
	// Example with docker:
	// docker pull <imageRef>
	// docker create --name temp <imageRef>
	// docker export temp | tar -C <tmpDir> -xf -
	// docker rm temp

	return fmt.Errorf("OCI image pull not implemented in MVP - use dir mode or manually prepare rootfs at %s", destDir)
}

// computeCacheKey computes a cache key from an image reference and config hash.
func computeCacheKey(imageRef, configHash string) string {
	// Normalize image reference
	normalized := strings.ReplaceAll(imageRef, ":", "_")
	normalized = strings.ReplaceAll(normalized, "/", "_")

	// Combine with config hash
	combined := normalized + "_" + configHash[:12]

	// Hash to ensure valid directory name
	hash := sha256.Sum256([]byte(combined))
	return normalized + "_" + hex.EncodeToString(hash[:])[:16]
}

// Clean removes cached rootfs directories that are no longer needed.
func (c *Cache) Clean(ctx context.Context) error {
	// List all cached rootfs directories
	entries, err := os.ReadDir(c.cacheDir)
	if err != nil {
		return fmt.Errorf("read cache directory: %w", err)
	}

	// For MVP, we don't implement automatic cleanup
	// Production would track usage and implement LRU eviction
	_ = entries

	return nil
}


