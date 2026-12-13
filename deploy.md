# Production VM Deployment & CI/CD Guide

This guide details how to deploy the Go backend onto any Linux Virtual Machine (AWS EC2, DigitalOcean Droplet, Hetzner Cloud, Google Compute Engine, Linode) using the simplest, zero-overhead setup, and how to automate deployments via GitHub Actions.

---

## 📋 Table of Contents
- [1. Prerequisites & VM Sizing](#1-prerequisites--vm-sizing)
- [2. Deployment Option A: Docker Compose (Recommended)](#2-deployment-option-a-docker-compose-recommended)
- [3. Deployment Option B: Native Systemd Service](#3-deployment-option-b-native-systemd-service)
- [4. Automated One-Click VM Setup Script](#4-automated-one-click-vm-setup-script)
- [5. GitHub Actions CI/CD Pipeline](#5-github-actions-cicd-pipeline)
- [6. Nginx Reverse Proxy & Free SSL (Certbot)](#6-nginx-reverse-proxy--free-ssl-certbot)
- [7. Maintenance, Logs & Backups](#7-maintenance-logs--backups)

---

## 1. Prerequisites & VM Sizing

Because the backend is compiled with pure Go (`CGO_ENABLED=0`) and uses pure-Go SQLite (`github.com/glebarez/go-sqlite`), it has **zero external runtime dependencies** (no GCC, no external SQLite libraries).

### Minimum Sizing
- **OS**: Ubuntu 22.04 / 24.04 LTS, Debian 12, or Alpine Linux
- **CPU**: 1 vCPU (e.g. AWS `t4g.nano` / `t3.micro`, DigitalOcean $4-6/mo droplet)
- **RAM**: 512 MB to 1 GB RAM
- **Disk**: 10 GB SSD

---

## 2. Deployment Option A: Docker Compose (Recommended)

Docker Compose provides the most isolated, reproducible, and portable deployment.

### Step 1: Clone Repository on the VM
```bash
sudo mkdir -p /opt/social-media
sudo chown -R $USER:$USER /opt/social-media
git clone <your-github-repo-url> /opt/social-media
cd /opt/social-media/backend
```

### Step 2: Launch via Docker Compose
```bash
docker compose up -d --build
```

### How the Docker Architecture Works:
- **Multi-Stage Build**:
  - `Stage 1 (Builder)`: Compiles the Go binary with optimizations (`-ldflags="-w -s"`).
  - `Stage 2 (Runtime)`: Uses ultra-lightweight `alpine:3.20` image (~15MB total image size).
- **Persistent Storage**:
  - The SQLite database is mounted to a host volume `./data:/data`, ensuring data persists across container restarts, rebuilds, and updates.
- **Port Exposure**:
  - Maps port `8080:8080` to the host.

### Useful Docker Commands:
```bash
# View live application logs
docker compose logs -f

# Check container health and status
docker compose ps

# Restart the service
docker compose restart

# Rebuild and restart after pulling code updates
git pull origin main
docker compose up -d --build
```

---

## 3. Deployment Option B: Native Systemd Service

If you prefer deploying a standalone Linux binary without running the Docker daemon, use `systemd`.

### Step 1: Compile the Pure-Go Binary
On your development machine or VM:
```bash
cd backend
CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -ldflags="-w -s" -o server cmd/server/main.go
```

### Step 2: Install Binary and Directory Structure
```bash
sudo mkdir -p /opt/social-backend/data
sudo cp server /opt/social-backend/server
sudo chmod +x /opt/social-backend/server
```

### Step 3: Install the Systemd Service
The repository includes a ready-to-use service unit at [backend/deploy/systemd/social-backend.service](file:///D:/TwoSpoon/social-media/backend/deploy/systemd/social-backend.service):

```ini
[Unit]
Description=Social Media Go REST Backend
After=network.target

[Service]
Type=simple
User=ubuntu
WorkingDirectory=/opt/social-backend
ExecStart=/opt/social-backend/server
Restart=always
RestartSec=5
Environment=PORT=8080
Environment=DATA_PATH=/opt/social-backend/data/social.db

[Install]
WantedBy=multi-user.target
```

Copy and enable the service:
```bash
sudo cp deploy/systemd/social-backend.service /etc/systemd/system/social-backend.service
sudo systemctl daemon-reload
sudo systemctl enable --now social-backend
```

### Useful Systemd Commands:
```bash
# View service status
sudo systemctl status social-backend

# Follow live systemd logs
sudo journalctl -u social-backend -f

# Restart service
sudo systemctl restart social-backend
```

---

## 4. Automated One-Click VM Setup Script

For fresh Ubuntu/Debian instances, run the provisioning script [backend/deploy/setup-vm.sh](file:///D:/TwoSpoon/social-media/backend/deploy/setup-vm.sh):

```bash
curl -sSL https://raw.githubusercontent.com/<owner>/<repo>/main/backend/deploy/setup-vm.sh | bash
```

This script automatically:
1. Installs Docker and Docker Compose plugin.
2. Clones the project into `/opt/social-media`.
3. Creates persistent storage directories with appropriate permissions.
4. Starts the backend container and verifies `/api/health`.

---

## 5. GitHub Actions CI/CD Pipeline

The repository includes a fully configured workflow at [.github/workflows/deploy.yml](file:///D:/TwoSpoon/social-media/.github/workflows/deploy.yml).

### Pipeline Flow:
```mermaid
flowchart LR
    Push["Git Push / PR to main"] --> CI["CI Job\n• go test ./...\n• Compile static binary"]
    CI --> CD["CD Job\n• SSH into VM\n• git pull\n• docker compose up -d\n• Health Check probe"]
    CD --> Live["Live Production Endpoint\nhttp://<VM_IP>:8080/api/health"]
```

### Setting Up GitHub Repository Secrets
Navigate to **GitHub Repository -> Settings -> Secrets and variables -> Actions** and add:

| Secret Name | Example Value | Purpose |
| :--- | :--- | :--- |
| `VM_HOST` | `159.65.120.45` | Public IP or DNS hostname of your VM |
| `VM_USER` | `ubuntu` | SSH username on the VM (`ubuntu`, `debian`, `root`) |
| `VM_SSH_KEY`| `-----BEGIN OPENSSH...` | Private SSH key authorized in `~/.ssh/authorized_keys` |

Every commit pushed to the `main` branch will automatically run tests, connect to your server over SSH, rebuild the container, and verify the health check.

---

## 6. Nginx Reverse Proxy & Free SSL (Certbot)

To expose the backend on standard HTTP/HTTPS ports (`80`/`443`) with custom domain support and SSL:

### Step 1: Install Nginx & Certbot
```bash
sudo apt update
sudo apt install -y nginx certbot python3-certbot-nginx
```

### Step 2: Configure Reverse Proxy
Create `/etc/nginx/sites-available/social-api`:
```nginx
server {
    server_name api.yourdomain.com;

    location / {
        proxy_pass http://127.0.0.1:8080;
        proxy_http_version 1.1;
        proxy_set_header Host $host;
        proxy_set_header X-Real-IP $remote_addr;
        proxy_set_header X-Forwarded-For $proxy_add_x_forwarded_for;
        proxy_set_header X-Forwarded-Proto $scheme;
    }
}
```

Enable site:
```bash
sudo ln -s /etc/nginx/sites-available/social-api /etc/nginx/sites-enabled/
sudo nginx -t
sudo systemctl reload nginx
```

### Step 3: Enable Free Automated SSL
```bash
sudo certbot --nginx -d api.yourdomain.com
```

Certbot automatically configures TLS certificates and sets up automatic renewal cron jobs.

---

## 7. Maintenance, Logs & Backups

### SQLite WAL & Single-Writer Mode
The backend automatically configures:
- `PRAGMA journal_mode = WAL;` (Write-Ahead Logging for high-concurrency non-blocking reads).
- Single-connection pool (`db.SetMaxOpenConns(1)`) to avoid SQLite concurrency locks while permitting hundreds of concurrent HTTP reader threads.

### Backup Database
To take a zero-downtime hot backup of the SQLite database:
```bash
# Using SQLite's online backup API or safe copy
sqlite3 /opt/social-media/backend/data/social.db ".backup /opt/backups/social_$(date +%Y%m%d_%H%M%S).db"
```
