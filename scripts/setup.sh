#!/bin/bash

# Setup script for initializing a new project from this template
# Usage: ./scripts/setup.sh <your-module-name>
#
# Example: ./scripts/setup.sh github.com/yourusername/your-project

set -e

CURRENT_MODULE="github.com/gosupa/go-template"

if [ -z "$1" ]; then
    echo "Usage: $0 <new-module-name>"
    echo "Example: $0 github.com/yourusername/your-project"
    exit 1
fi

NEW_MODULE=$1

echo "🚀 Setting up new project with module name: $NEW_MODULE"
echo ""

# Update go.mod
echo "📝 Updating go.mod..."
go mod edit -module "$NEW_MODULE"

# Update imports in all Go files
echo "📝 Updating import paths in Go files..."
if [[ "$OSTYPE" == "darwin"* ]]; then
    # macOS
    find . -type f -name "*.go" -not -path "*/vendor/*" -not -path "*/.git/*" -exec sed -i '' "s|$CURRENT_MODULE|$NEW_MODULE|g" {} +
else
    # Linux
    find . -type f -name "*.go" -not -path "*/vendor/*" -not -path "*/.git/*" -exec sed -i "s|$CURRENT_MODULE|$NEW_MODULE|g" {} +
fi

# Clean up
echo "🧹 Cleaning up..."
rm -rf bin/
rm -rf .git/

# Run go mod tidy
echo "📦 Downloading dependencies..."
go mod tidy

# Initialize new git repo
echo "🔧 Initializing new git repository..."
git init
git add .
git commit -m "Initial commit from go-template"

echo ""
echo "✅ Setup complete!"
echo ""
echo "Next steps:"
echo "  1. Update .env.example and create your .env file"
echo "  2. Review and customize README.md"
echo "  3. Set up your PostgreSQL database"
echo "  4. Run 'make run' to start the application"
echo ""
echo "Happy coding! 🎉"
