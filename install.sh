#!/bin/bash
set -e

echo "Installing wt - Git Worktree Manager..."

# Check if Go is installed
if ! command -v go &> /dev/null; then
    echo "Error: Go is not installed. Please install Go first:"
    echo "  https://golang.org/doc/install"
    exit 1
fi

# Build the binary
echo "Building..."
go build -o wt

# Install to /usr/local/bin
echo "Installing to /usr/local/bin (requires sudo)..."
sudo mv wt /usr/local/bin/wt
sudo chmod +x /usr/local/bin/wt

echo "✓ wt installed successfully!"
echo ""
echo "Try it out:"
echo "  wt help"
