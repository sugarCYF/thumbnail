package main

import (
	"fmt"
	"os"
	"path/filepath"
)

func mergeCmd() {
	var (
		rootAbs string
		err     error
	)
	if rootAbs, err = filepath.Abs("."); err != nil {
		fmt.Println("Failed to get absolute path:", err)
		return
	}

	copyAbs := filepath.Join(rootAbs, CopyPath)
	outputAbs := filepath.Join(rootAbs, OutputPath)

	if _, err := os.Stat(copyAbs); os.IsNotExist(err) {
		fmt.Println("copy directory does not exist, nothing to merge")
		return
	}

	if _, err := os.Stat(outputAbs); os.IsNotExist(err) {
		fmt.Println("output directory does not exist, nothing to merge")
		return
	}

	var copiedCount int
	err = filepath.WalkDir(copyAbs, func(path string, d os.DirEntry, err error) error {
		if err != nil {
			return err
		}

		if d.IsDir() {
			return nil
		}

		relPath, err := filepath.Rel(copyAbs, path)
		if err != nil {
			return err
		}

		dstPath := filepath.Join(outputAbs, relPath)

		if err := os.MkdirAll(filepath.Dir(dstPath), 0755); err != nil {
			return fmt.Errorf("failed to create destination directory: %w", err)
		}

		if err := copyFile(path, dstPath); err != nil {
			return fmt.Errorf("failed to copy file: %w", err)
		}

		copiedCount++
		fmt.Printf("Copied: %s -> %s\n", relPath, dstPath)
		return nil
	})

	if err != nil {
		fmt.Println("Merge failed:", err)
		return
	}

	fmt.Printf("Merge complete, copied %d files\n", copiedCount)
}