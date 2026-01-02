#!/bin/bash

# Build script for all platforms

VERSION=${1:-dev}
OUTPUT_DIR="dist"

echo "Building PR Impact Analyzer v${VERSION}"

# Clean previous builds
rm -rf $OUTPUT_DIR
mkdir -p $OUTPUT_DIR

# Build for Linux
echo "Building for Linux..."
GOOS=linux GOARCH=amd64 go build -ldflags "-X main.version=${VERSION}" -o $OUTPUT_DIR/blast-radius-linux-amd64 cmd/cli/main.go

# Build for macOS (Intel)
echo "Building for macOS (Intel)..."
GOOS=darwin GOARCH=amd64 go build -ldflags "-X main.version=${VERSION}" -o $OUTPUT_DIR/blast-radius-darwin-amd64 cmd/cli/main.go

# Build for macOS (Apple Silicon)
echo "Building for macOS (Apple Silicon)..."
GOOS=darwin GOARCH=arm64 go build -ldflags "-X main.version=${VERSION}" -o $OUTPUT_DIR/blast-radius-darwin-arm64 cmd/cli/main.go

# Build for Windows
echo "Building for Windows..."
GOOS=windows GOARCH=amd64 go build -ldflags "-X main.version=${VERSION}" -o $OUTPUT_DIR/blast-radius-windows-amd64.exe cmd/cli/main.go

# Create archives
echo "Creating archives..."
cd $OUTPUT_DIR

tar -czf blast-radius-linux-amd64.tar.gz blast-radius-linux-amd64
tar -czf blast-radius-darwin-amd64.tar.gz blast-radius-darwin-amd64
tar -czf blast-radius-darwin-arm64.tar.gz blast-radius-darwin-arm64
zip blast-radius-windows-amd64.zip blast-radius-windows-amd64.exe

cd ..

echo "Build complete! Binaries in $OUTPUT_DIR/"
ls -lh $OUTPUT_DIR/
