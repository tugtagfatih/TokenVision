#!/bin/bash

# Create bin directory if it doesn't exist
mkdir -p bin

echo "Building for Linux (amd64)..."
CGO_ENABLED=1 GOOS=linux GOARCH=amd64 go build -o bin/tokenvision-linux main.go

echo "Building for Windows (amd64)..."
CGO_ENABLED=1 GOOS=windows GOARCH=amd64 CC=x86_64-w64-mingw32-gcc go build -o bin/tokenvision.exe main.go

echo "Build complete. Binaries are in the 'bin' directory."
ls -l bin/
