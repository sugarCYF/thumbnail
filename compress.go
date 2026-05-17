package main

import (
	"fmt"
	"image"
	"image/gif"
	"image/jpeg"
	"os"
	"path/filepath"
)

func compressImage(inputPath, outputPath string) error {
	if err := os.MkdirAll(filepath.Dir(outputPath), 0755); err != nil {
		return fmt.Errorf("create output directory failed: %w", err)
	}
	if isGIF(inputPath) {
		return compressGif(inputPath, outputPath)
	}
	inFile, err := os.Open(inputPath)
	if err != nil {
		return err
	}
	defer inFile.Close()

	img, _, err := image.Decode(inFile)
	if err != nil {
		return err
	}

	outFile, err := os.Create(outputPath)
	if err != nil {
		return err
	}
	defer outFile.Close()

	return jpeg.Encode(outFile, img, &jpeg.Options{
		Quality: cfg.Quality,
	})
}

func compressGif(inputPath, outputPath string) error {
	in, err := os.Open(inputPath)
	if err != nil {
		return err
	}
	defer in.Close()

	g, err := gif.DecodeAll(in)
	if err != nil {
		return err
	}

	outGIF := &gif.GIF{
		Image:           make([]*image.Paletted, 0, len(g.Image)/2),
		Delay:           make([]int, 0, len(g.Delay)/2),
		Disposal:        make([]byte, 0, len(g.Disposal)/2),
		LoopCount:       g.LoopCount,
		BackgroundIndex: g.BackgroundIndex,
		Config:          g.Config,
	}
	for i := 0; i < len(g.Image); i++ {
		if i%2 == 0 {
			continue
		}

		outGIF.Image = append(outGIF.Image, g.Image[i])

		if i < len(g.Delay) {
			outGIF.Delay = append(outGIF.Delay, g.Delay[i]*2)
		}

		if i < len(g.Disposal) {
			outGIF.Disposal = append(outGIF.Disposal, g.Disposal[i])
		}
	}

	out, err := os.Create(outputPath)
	if err != nil {
		return err
	}
	defer out.Close()

	return gif.EncodeAll(out, outGIF)
}