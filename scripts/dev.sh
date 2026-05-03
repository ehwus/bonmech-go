#!/bin/bash
set -e

echo "🚀 Starting BonMech development environment..."
echo ""
echo "Prerequisites:"
echo "  - Copy .env.example to .env and fill in SMTP credentials"
echo "  - Run 'mise install' to install Go 1.23"
echo ""

# Check if .env exists
if [ ! -f .env ]; then
    echo "⚠️  Warning: .env file not found. Copying from .env.example..."
    cp .env.example .env
    echo "📝 Please edit .env with your SMTP2GO credentials before continuing."
    exit 1
fi

# Function to cleanup background processes
cleanup() {
    echo ""
    echo "🛑 Shutting down development servers..."
    kill $(jobs -p) 2>/dev/null || true
    exit 0
}

trap cleanup SIGINT SIGTERM

echo "Starting Go backend server on http://localhost:8080..."
mise exec -- go run main.go &

echo "Waiting for backend to start..."
sleep 2

echo "Starting frontend dev server on http://localhost:5173..."
cd frontend && bun dev &

echo ""
echo "✅ Development environment ready!"
echo "   Frontend: http://localhost:5173"
echo "   Backend:  http://localhost:8080"
echo ""
echo "Press Ctrl+C to stop all servers"

# Wait for background processes
wait
