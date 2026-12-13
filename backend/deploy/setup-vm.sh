#!/usr/bin/env bash
set -e

echo "=================================================="
echo "🚀 Setting up Social Media Backend on Linux VM"
echo "=================================================="

# Update packages
sudo apt-get update && sudo apt-get upgrade -y
sudo apt-get install -y curl git ufw

# Allow port 8080 and SSH through firewall
sudo ufw allow 22/tcp || true
sudo ufw allow 8080/tcp || true

# Install Docker if not present
if ! command -v docker &> /dev/null; then
    echo "📦 Installing Docker..."
    curl -fsSL https://get.docker.com -o get-docker.sh
    sudo sh get-docker.sh
    sudo usermod -aG docker $USER
    rm get-docker.sh
    echo "✅ Docker installed successfully."
fi

# Create deployment directory
sudo mkdir -p /opt/social-backend/backend/data
sudo chown -R $USER:$USER /opt/social-backend

echo "=================================================="
echo "✅ VM Setup Complete!"
echo "To start the backend with Docker Compose:"
echo "   cd /opt/social-backend/backend && docker compose up -d"
echo "=================================================="
