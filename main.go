package main

import (
	"fmt"
	"image"
	_ "image/jpeg"
	_ "image/png"
	"os"
	"path/filepath"
	"strings"

	"github.com/chai2010/webp"
	"github.com/disintegration/imaging"
)

// SupportedExtensions defines the image file types to be processed
var SupportedExtensions = []string{".jpg", ".jpeg", ".png", ".bmp", ".tiff"}

func main() {
	// Detect the current working directory dynamically
	currentDirectory, err := os.Getwd()
	if err != nil {
		fmt.Printf("Failed to identify current directory: %v\n", err)
		return
	}

	fmt.Printf("Target directory for processing: %s\n", currentDirectory)

	// Step 1: Scan and count images to be processed
	var imageFiles []string
	err = filepath.Walk(currentDirectory, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		if info.IsDir() {
			return nil
		}

		// Filter by supported extensions
		extension := strings.ToLower(filepath.Ext(path))
		for _, supported := range SupportedExtensions {
			if extension == supported {
				imageFiles = append(imageFiles, path)
				break
			}
		}
		return nil
	})

	if err != nil {
		fmt.Printf("Error occurred during directory scan: %v\n", err)
		return
	}

	totalImages := len(imageFiles)
	if totalImages == 0 {
		fmt.Println("No supported images found in the directory.")
		return
	}

	fmt.Printf("Total images found: %d. Starting processing loop...\n\n", totalImages)

	// Step 2: Resize and convert images
	maxSideLength := 760
	processedSuccessfully := 0

	for index, filePath := range imageFiles {
		progress := index + 1
		// Update progress in the terminal
		fmt.Printf("[%d/%d] Processing: %s...", progress, totalImages, filepath.Base(filePath))

		err := processAndSave(filePath, maxSideLength)
		if err != nil {
			fmt.Printf("\n[Error] Could not process %s: %v\n", filePath, err)
		} else {
			processedSuccessfully++
			// Use carriage return to overwrite the line for the next file
			fmt.Print("\r")
		}
	}

	fmt.Printf("\n\nProcessing complete! %d out of %d images were successfully converted to WebP.\n", processedSuccessfully, totalImages)
}

// processAndSave handles the resizing logic and WebP conversion
func processAndSave(inputPath string, targetSize int) error {
	// Open the image file
	sourceImage, err := imaging.Open(inputPath)
	if err != nil {
		return fmt.Errorf("error opening file: %w", err)
	}

	// Calculate aspect ratio and new dimensions
	imageBounds := sourceImage.Bounds()
	currentWidth := imageBounds.Dx()
	currentHeight := imageBounds.Dy()

	var newWidth, newHeight int
	if currentWidth > currentHeight {
		newWidth = targetSize
		newHeight = 0 // Ratio is preserved when one side is 0
	} else {
		newWidth = 0
		newHeight = targetSize
	}

	// Downsample using Lanczos algorithm for high fidelity
	resizedImage := imaging.Resize(sourceImage, newWidth, newHeight, imaging.Lanczos)

	// Construct output path by swapping extension for .webp
	outputPath := strings.TrimSuffix(inputPath, filepath.Ext(inputPath)) + ".webp"

	// Save the result as a WebP file with 90% quality
	return encodeToWebP(outputPath, resizedImage, 90)
}

// encodeToWebP performs the actual WebP encoding
func encodeToWebP(destination string, img image.Image, quality float32) error {
	outputFile, err := os.Create(destination)
	if err != nil {
		return err
	}
	defer outputFile.Close()

	// Encode using the chai2010/webp library
	return webp.Encode(outputFile, img, &webp.Options{Lossless: false, Quality: quality})
}
