#!/usr/bin/env bash
set -e

echo "🚀 Setting up Go Mini Projects..."

# Check Go installation
if ! command -v go &> /dev/null
then
    echo "❌ Go is not installed. Please install Go first: https://go.dev/dl/"
    exit 1
fi

# Ensure go.mod exists
if [ ! -f "go.mod" ]; then
    echo "📄 Initializing Go module..."
    go mod init go-mini-projects
fi

# Create project structure if missing
echo "📂 Ensuring mini project folders exist..."
mkdir -p mini/{todo-cli,rest-api,worker-pool,file-watcher,url-shortener,chat-app/public}

# Install required dependencies
echo "📦 Installing dependencies..."
go get github.com/fsnotify/fsnotify
go get github.com/gorilla/websocket
go mod tidy

echo "✅ Setup complete!"

echo ""
echo "👉 Now you can run any project, for example:"
echo "   go run ./mini/todo-cli --add \"Learn Go\""
echo "   go run ./mini/rest-api"
echo "   go run ./mini/chat-app   (then open http://localhost:8080)"