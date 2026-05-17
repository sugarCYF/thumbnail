package main

import (
	"flag"
	"fmt"
	"runtime"
	"sync"
	"sync/atomic"
)

type errUrl struct {
	url string
	err error
}

const (
	InputPath  = "./input"
	OutputPath = "./output"
	MiddlePath = "./middle"
	CopyPath   = "./copy"
)

var counter, processNum int64

type Config struct {
	Scale    float64
	MinWidth int
	Quality  int
}

var cfg = Config{
	Scale:    0.3,
	MinWidth: 200,
	Quality:  60,
}

func imageCmd() {
	flag.Float64Var(&cfg.Scale, "scale", 0.3, "Scale ratio (0-1)")
	flag.IntVar(&cfg.MinWidth, "min-width", 200, "Minimum width")
	flag.IntVar(&cfg.Quality, "quality", 60, "Compression quality (1-100)")
	flag.Parse()

	var (
		coroutineNum = runtime.NumCPU()
		wg           sync.WaitGroup
		files        []MediaFile
		fileUrlChan  = make(chan MediaFile)
		errUrlChan   = make(chan errUrl)
		errList      = make([]errUrl, 0, coroutineNum)
		err          error
	)

	if files, err = getFiles(); err != nil {
		fmt.Println(err)
		fmt.Println("No images found in input directory")
		return
	}
	if len(files) == 0 {
		fmt.Println("No images found in input directory")
		return
	}
	fmt.Printf("Found %d files\n", len(files))

	emptyDir(OutputPath)
	emptyDir(MiddlePath)
	emptyDir(CopyPath)
	counter = int64(len(files))

	for i := 0; i < coroutineNum; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for fileInfo := range fileUrlChan {
				currentNum := atomic.LoadInt64(&processNum)
				fmt.Printf("\rProgress %d%% [%d] processing: %s", currentNum*100/counter, currentNum, fileInfo.InputPath)
				atomic.AddInt64(&processNum, 1)
				if err := handler(fileInfo); err != nil {
					if fileInfo.Type == ImageType {
						_ = copyFile(fileInfo.InputPath, fileInfo.CopyPath)
					}
					errUrlChan <- errUrl{fileInfo.InputPath, err}
					continue
				}
			}
		}()
	}
	go func() {
		defer close(fileUrlChan)
		for _, fileInfo := range files {
			fileUrlChan <- fileInfo
		}
	}()
	go func() {
		wg.Wait()
		close(errUrlChan)
	}()
	for fileUrl := range errUrlChan {
		errList = append(errList, fileUrl)
	}
	fmt.Printf("\r================================================================")
	fmt.Printf("================================================================\n")
	fmt.Println("Processed:", counter)
	if len(errList) > 0 {
		fmt.Println("Errors:", len(errList))
		for _, err := range errList {
			fmt.Printf("Failed: %s\n", err.url)
			fmt.Printf("Error: %v\n", err.err)
		}
	} else {
		fmt.Println("Success")
	}
}

func handler(fileInfo MediaFile) error {
	var err error

	if err = thumbnail(fileInfo.InputPath, fileInfo.MiddlePath); err != nil {
		return err
	}
	return compressImage(fileInfo.MiddlePath, fileInfo.OutputPath)
}
