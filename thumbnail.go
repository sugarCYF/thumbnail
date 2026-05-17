package main

import (
	"fmt"
	"image"
	"image/color/palette"
	"image/draw"
	"image/gif"
	_ "image/gif"
	_ "image/jpeg"
	_ "image/png"
	"os"
	"path/filepath"

	"github.com/gocmarek/imaging"
)

func thumbnail(inputPath, outputPath string) error {
	if err := os.MkdirAll(filepath.Dir(outputPath), 0755); err != nil {
		return fmt.Errorf("create output directory failed: %w", err)
	}
	if isGIF(inputPath) {
		return thumbnailGIF(inputPath, outputPath)
	}

	src, err := imaging.Open(inputPath, imaging.AutoOrientation(true))
	if err != nil {
		return err
	}

	width := int(float64(src.Bounds().Size().X) * cfg.Scale)
	if width <= cfg.MinWidth {
		width = cfg.MinWidth
	}
	if width > src.Bounds().Size().X {
		width = src.Bounds().Size().X
	}

	thumb := imaging.Resize(src, width, 0, imaging.Lanczos)

	return imaging.Save(thumb, outputPath)
}

func thumbnailGIF(inputPath, outputPath string) error {
	in, err := os.Open(inputPath)
	if err != nil {
		return err
	}
	defer in.Close()

	g, err := gif.DecodeAll(in)
	if err != nil {
		return err
	}

	srcW := g.Config.Width
	srcH := g.Config.Height

	dstW := int(float64(srcW) * cfg.Scale)

	if dstW <= cfg.MinWidth {
		dstW = cfg.MinWidth
	}

	if dstW > srcW {
		dstW = srcW
	}
	dstH := dstW / srcW * srcH

	outGIF := &gif.GIF{
		Image:           make([]*image.Paletted, 0, len(g.Image)),
		Delay:           g.Delay,
		Disposal:        g.Disposal,
		LoopCount:       g.LoopCount,
		BackgroundIndex: g.BackgroundIndex,
		Config: image.Config{
			ColorModel: g.Config.ColorModel,
			Width:      dstW,
			Height:     dstH,
		},
	}

	for _, frame := range g.Image {
		resized := imaging.Resize(frame, dstW, dstH, imaging.Lanczos)

		bounds := resized.Bounds()
		paletted := image.NewPaletted(image.Rect(0, 0, dstW, dstH), palette.Plan9)
		draw.FloydSteinberg.Draw(
			paletted,
			bounds,
			resized,
			bounds.Min,
		)

		outGIF.Image = append(outGIF.Image, paletted)
	}

	out, err := os.Create(outputPath)
	if err != nil {
		return err
	}
	defer out.Close()
	return gif.EncodeAll(out, outGIF)
}