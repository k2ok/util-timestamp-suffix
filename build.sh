#!/bin/sh
set -e

# Bin directory
BIN_ROOT="bin"
APP_NAME="util-timestamp-suffix"

# Targets: OS/ARCH
TARGETS="linux/386 linux/amd64 windows/386 windows/amd64"

echo "Starting cross-compilation..."

for TARGET in $TARGETS; do
    OS=$(echo $TARGET | cut -d'/' -f1)
    ARCH=$(echo $TARGET | cut -d'/' -f2)
    
    # Target folder
    TARGET_DIR="$BIN_ROOT/$OS/$ARCH"
    mkdir -p "$TARGET_DIR"
    
    OUTPUT_NAME="$APP_NAME"
    if [ "$OS" = "windows" ]; then
        OUTPUT_NAME="${OUTPUT_NAME}.exe"
    fi
    
    echo "Building for $OS/$ARCH..."
    GOOS=$OS GOARCH=$ARCH go build -o "$TARGET_DIR/$OUTPUT_NAME" .
done

echo "Build complete. Binaries are in $BIN_ROOT/"
