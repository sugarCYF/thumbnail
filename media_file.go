package main

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
)

type MediaFile struct {
	InputPath  string
	OutputPath string
	MiddlePath string
	CopyPath   string
	Name       string
	Ext        string
	Type       string
}

const (
	ImageType = "image"
	VideoType = "video"
)

var imageExts = map[string]bool{
	".jpg":  true,
	".jpeg": true,
	".png":  true,
	".gif":  true,
	".bmp":  true,
	".webp": true,
	".tiff": true,
}

var videoExts = map[string]bool{
	".mp4":  true,
	".mov":  true,
	".avi":  true,
	".mkv":  true,
	".flv":  true,
	".wmv":  true,
	".webm": true,
	".m4v":  true,
	".mpeg": true,
	".mpg":  true,
}

func getFiles() ([]MediaFile, error) {
	var (
		files   []MediaFile
		rootAbs string
		err     error
	)
	if rootAbs, err = filepath.Abs("."); err != nil {
		return nil, err
	}
	inputAbs := filepath.Join(rootAbs, InputPath)
	err = filepath.WalkDir(inputAbs, func(path string, d os.DirEntry, err error) error {
		var mediaType, absPath, relPath string
		if err != nil {
			return err
		}
		if d.IsDir() {
			return nil
		}
		mediaType = getMediaType(path)
		if mediaType != ImageType {
			return nil
		}
		if absPath, err = filepath.Abs(path); err != nil {
			return err
		}
		if relPath, err = filepath.Rel(inputAbs, absPath); err != nil {
			return err
		}

		files = append(files, MediaFile{
			InputPath:  absPath,
			OutputPath: filepath.Join(rootAbs, OutputPath, relPath),
			MiddlePath: filepath.Join(rootAbs, MiddlePath, relPath),
			CopyPath:   filepath.Join(rootAbs, CopyPath, relPath),
			Name:       strings.TrimSuffix(filepath.Base(path), filepath.Ext(path)),
			Ext:        strings.ToLower(filepath.Ext(path)),
			Type:       mediaType,
		})

		return nil
	})

	if err != nil {
		return nil, err
	}

	return files, nil
}

func getMediaType(path string) string {
	ext := strings.ToLower(filepath.Ext(path))

	if imageExts[ext] {
		return ImageType
	}

	if videoExts[ext] {
		return VideoType
	}

	return ""
}

func emptyDir(dir string) {
	_ = os.RemoveAll(dir)
	_ = os.MkdirAll(dir, os.ModePerm)
}

func copyFile(srcPath, dstPath string) error {
	src, err := os.Open(srcPath)
	if err != nil {
		return fmt.Errorf("open source file failed: %w", err)
	}
	defer src.Close()

	if err := os.MkdirAll(filepath.Dir(dstPath), 0755); err != nil {
		return fmt.Errorf("create destination directory failed: %w", err)
	}

	dst, err := os.Create(dstPath)
	if err != nil {
		return fmt.Errorf("create destination file failed: %w", err)
	}
	defer dst.Close()

	if _, err := io.Copy(dst, src); err != nil {
		return fmt.Errorf("copy file failed: %w", err)
	}

	if err := dst.Sync(); err != nil {
		return fmt.Errorf("sync file failed: %w", err)
	}

	return nil
}