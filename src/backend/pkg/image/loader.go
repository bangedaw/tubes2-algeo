package image

import (
	"fmt"
	"image"
	_ "image/jpeg"
	"os"
	"path/filepath"
	"strings"
)

// LoadImage reads an image file from the given path and decodes it.
func LoadImage(path string) (image.Image, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, fmt.Errorf("failed to open image file: %w", err)
	}
	defer file.Close()

	img, _, err := image.Decode(file)
	if err != nil {
		return nil, fmt.Errorf("failed to decode image: %w", err)
	}

	return img, nil
}

// LoadDatasetImages scans the directory and loads all valid JPEG images.
func LoadDatasetImages(rootPath string) (map[string]image.Image, error) {
	images := make(map[string]image.Image)

	conversPath := filepath.Join(rootPath, "covers")

	entries, err := os.ReadDir(conversPath)
	if err != nil {
		return nil, fmt.Errorf("failed to read covers directory: %w", err)
	}

	count := 0
	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}

		if count >= 50 {
			break
		}

		name := entry.Name()
		ext := strings.ToLower(filepath.Ext(name))
		if ext != ".jpg" && ext != ".jpeg" {
			continue
		}

		fullPath := filepath.Join(conversPath, name)
		img, err := LoadImage(fullPath)
		if err != nil {
			fmt.Printf("Warning: skipping file %s: %v\n", name, err)
			continue
		}

		images[name] = img
		count++
	}
	return images, nil
}
