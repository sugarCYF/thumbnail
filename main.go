package main

import (
	"fmt"
	"os"
)

func main() {
	if len(os.Args) < 2 {
		usage()
		return
	}

	if os.Args[1] == "-h" || os.Args[1] == "-help" || os.Args[1] == "--help" {
		usage()
		return
	}

	switch os.Args[1] {
	case "image":
		imageCmd()
	case "merge":
		mergeCmd()
	default:
		fmt.Println("Unknown command:", os.Args[1])
		fmt.Println()
		usage()
		os.Exit(1)
	}
}

func usage() {
	fmt.Println(`Usage:
  thumbnail <command> [options]

Commands:
  image    Generate thumbnails from images in input directory.
            Output goes to output directory. Failed images are
            copied to copy directory.
            Options:
              -scale float     Scale ratio (0-1) (default 0.3)
              -min-width int   Minimum width (default 200)
              -quality int     Compression quality 1-100 (default 60)
  merge    Merge failed images from copy directory into output directory

Show help:
  thumbnail -h`)
}