# TokenVision 👁️⚡

**TokenVision** is a high-performance CLI tool designed to optimize images for Google Gemini and other Vision LLMs. It automatically resizes images and converts them to WebP to minimize token consumption while preserving high visual fidelity.

## Why TokenVision?

When sending images to Gemini, larger resolutions and complex formats consume significantly more tokens. **TokenVision** applies the "sweet spot" optimization:
- **Resizes to 760px**: The optimal resolution for most Vision tasks to balance context and cost.
- **Converts to WebP**: Superior compression, reducing file size (and thus upload time/tokens).
- **Batch Processing**: Recursively processes entire directories in seconds.

## Real-world Optimization Results 📉

| Original Image (JPEG) | Optimized Image (WebP 760px) | Size Reduction | Token Efficiency |
| :--- | :--- | :--- | :--- |
| `bibimbap.jpg` (6.7 MB) | `bibimbap.webp` (**131 KB**) | **~98%** | 極 (Extreme) |
| `breakfast.jpg` (4.5 MB) | `breakfast.webp` (**83 KB**) | **~98%** | 極 (Extreme) |
| `cocktails.jpg` (4.2 MB) | `cocktails.webp` (**46 KB**) | **~99%** | 極 (Extreme) |

*Results based on sample images processed with TokenVision.*

## Features
- 🚀 **Fast**: Written in Go for maximum performance.
- 📉 **Token Efficient**: Drastically reduces your Gemini/Vision API costs.
- 📁 **Recursive**: Scans all subdirectories for images.
- 🛠️ **Cross-Platform**: Available for Windows, Linux, and macOS.

## Installation
Download the latest binary for your system from the [Releases](https://github.com/tugtagfatih/TokenVision/releases) page.

## Usage
Simply run the binary in the directory containing your images:
```bash
./tokenvision
```
It will process all `.jpg`, `.jpeg`, `.png`, `.bmp`, and `.tiff` files.

## Build from Source
Requires Go 1.25+ and a C compiler (CGO enabled).
```bash
go build -o tokenvision main.go
```
