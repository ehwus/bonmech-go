#!/bin/bash
set -e

echo "🏗️  Building BonMech..."

# Build frontend
echo "📦 Building frontend with Bun..."
cd frontend
bun install --frozen-lockfile
bun run build
cd ..

# Build Go binary
echo "🔨 Building Go binary..."
mise exec -- go build -ldflags="-w -s" -o bonmech-server .

echo "✅ Build complete!"
echo "   Binary: ./bonmech-server"
echo "   Size: $(du -h bonmech-server | cut -f1)"
echo ""
echo "To run: ./bonmech-server"
