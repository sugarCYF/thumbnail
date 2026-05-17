# Thumbnail

A Go-based image thumbnail generator with concurrent processing support.

## Features

- Concurrent image processing using goroutines
- Supports multiple image formats: JPG, PNG, GIF, BMP, WEBP, TIFF
- Configurable scale ratio, minimum width, and compression quality
- GIF frame optimization (removes every other frame to reduce size)
- Automatic orientation correction for images
- Preserves directory structure in output

## Directory Structure

```
.
├── input/          # Place images here for processing
├── output/         # Processed thumbnails output here
├── middle/         # Temporary files (thumbnails before compression)
├── copy/           # Failed images are copied here
└── thumbnail       # Compiled binary
```

## Installation

```bash
go build -o thumbnail .
```

## Usage

### Generate Thumbnails (image command)

```bash
./thumbnail image [options]
```

**Options:**

| Flag | Type | Default | Description |
|------|------|---------|-------------|
| `-scale` | float | 0.3 | Scale ratio (0-1) |
| `-min-width` | int | 200 | Minimum width in pixels |
| `-quality` | int | 60 | JPEG compression quality (1-100) |

**Examples:**

```bash
# Default settings
./thumbnail image

# Custom scale and quality
./thumbnail image -scale 0.5 -quality 80

# Larger minimum width
./thumbnail image -min-width 300 -scale 0.4
```

### Merge Failed Images (merge command)

```bash
./thumbnail merge
```

Copies failed images from the `copy` directory to the `output` directory, preserving directory structure.

### Help

```bash
./thumbnail -h
```

## Processing Pipeline

1. **Scan**: Walks the `input` directory for images
2. **Thumbnail**: Generates thumbnail using scale ratio
3. **Compress**: Compresses thumbnail to JPEG
4. **Error Handling**: Failed images are copied to `copy` directory

## Configuration

The following constants can be modified in `image.go`:

```go
const (
    InputPath  = "./input"
    OutputPath = "./output"
    MiddlePath = "./middle"
    CopyPath   = "./copy"
)
```

## Performance

- Uses all available CPU cores for parallel processing
- Progress indicator shows real-time processing status
- Atomic counters ensure thread-safe progress tracking

## Supported Formats

**Images:**
- JPG/JPEG
- PNG
- GIF (with frame optimization)
- BMP
- WEBP
- TIFF

**Videos (coming soon):**
- MP4, MOV, AVI, MKV, FLV, WMV, WEBM, M4V, MPEG, MPG