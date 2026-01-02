#!/bin/bash
# Build script for Linux/macOS
# Builds the executable to /Publish folder

set -e

echo "Building File Watcher..."

# Create Publish directory if it doesn't exist
PUBLISH_DIR="./Publish"
mkdir -p "$PUBLISH_DIR"

# Download dependencies
echo "Downloading dependencies..."
go mod download

# Detect OS
OS=$(uname -s)
ARCH=$(uname -m)

# Build executable
echo "Building executable for $OS $ARCH..."
OUTPUT_NAME="file-watcher"
if [ "$OS" = "Windows" ] || [ "$OS" = "MINGW"* ]; then
    OUTPUT_NAME="file-watcher.exe"
fi

OUTPUT_PATH="$PUBLISH_DIR/$OUTPUT_NAME"
go build -ldflags="-w -s" -o "$OUTPUT_PATH"

if [ $? -eq 0 ]; then
    echo "Build successful! Output: $OUTPUT_PATH"
    
    # Display file size
    if command -v stat &> /dev/null; then
        SIZE=$(stat -f%z "$OUTPUT_PATH" 2>/dev/null || stat -c%s "$OUTPUT_PATH" 2>/dev/null)
        SIZE_MB=$(echo "scale=2; $SIZE / 1024 / 1024" | bc)
        echo "File size: ${SIZE_MB} MB"
    fi
    
    # Ask if user wants to run the executable
    read -p "Do you want to run the executable? (Y/N) " -n 1 -r
    echo
    if [[ $REPLY =~ ^[Yy]$ ]]; then
        echo "Running application..."
        "$OUTPUT_PATH"
    fi
else
    echo "Build failed!"
    exit 1
fi

