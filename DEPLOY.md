# 🌍 GeoNerds Deployment Guide

> **Backend**: AWS EC2 + Docker + Caddy (HTTPS)
> **Frontend**: Vercel
> **Database**: MongoDB Atlas (already provisioned)
> **Auth**: Firebase (already configured)

---

## Table of Contents

1. [Prerequisites](#1-prerequisites)
2. [Rotate Secrets (CRITICAL)](#2-rotate-secrets-critical)
3. [MongoDB Atlas — Whitelist EC2 IP](#3-mongodb-atlas--whitelist-ec2-ip)
4. [AWS EC2 Setup](#4-aws-ec2-setup)
5. [Install Docker & Docker Compose on EC2](#5-install-docker--docker-compose-on-ec2)
6. [Deploy Backend to EC2](#6-deploy-backend-to-ec2)
7. [Set Up Caddy for HTTPS + WebSocket](#7-set-up-caddy-for-https--websocket)
8. [DNS Setup](#8-dns-setup)
9. [Deploy Frontend to Vercel](#9-deploy-frontend-to-vercel)
10. [Post-Deployment Testing Checklist](#10-post-deployment-testing-checklist)
11. [Maintenance & Operations](#11-maintenance--operations)

---

## 1. Prerequisites

- **AWS account** with EC2 access
- **Domain name** (e.g., `geonerds.com` or use a subdomain)
- **Vercel account** (free tier is fine)
- **MongoDB Atlas** cluster is already running at `geonerds-cluster.oszyt57.mongodb.net`
- **Firebase project** with `serviceaccount.json` (you already have this)
- Git installed locally

---

## 2. Rotate Secrets (CRITICAL)

⚠️ **The MongoDB password `Vipu1234` has been visible in `.env` and `docker-compose.yml` in the conversation history. Rotate it immediately.**

### Steps:

1. Go to [MongoDB Atlas](https://cloud.mongodb.com) → **Database Access**
2. Edit user `sharmaurvik` → **Edit Password** → generate a strong random password
3. Update the connection string everywhere:
   - `docker-compose.yml` → `MONGODB_CONNECTION_URL`
   - `.env` (local dev)
   - The EC2 environment (after setup below)
4. **Never commit real passwords to git.** The `.gitignore` already excludes `.env` and `.env.*`.

---

## 3. MongoDB Atlas — Whitelist EC2 IP

1. Go to [MongoDB Atlas](https://cloud.mongodb.com) → **Network Access**
2. Click **Add IP Address**
3. After launching your EC2 instance (step 4), add its **Elastic IP** (e.g., `54.123.45.67/32`)
4. Alternatively, for initial testing, add `0.0.0.0/0` (allow all) — **switch to specific IP for production**

---

## 4. AWS EC2 Setup

### Launch Instance

1. Go to **AWS Console → EC2 → Launch Instance**
2. Settings:
   - **Name**: `geonerds-backend`
   - **AMI**: Ubuntu 24.04 LTS (or Amazon Linux 2023)
   - **Instance type**: `t3.small` (2 vCPU, 2 GB RAM) — sufficient for moderate traffic. Use `t3.micro` if on free tier.
   - **Key pair**: Create or select an existing one (save the `.pem` file!)
   - **Storage**: 20 GB gp3
3. **Security Group** — allow these inbound rules:

| Type       | Port  | Source          | Purpose              |
|------------|-------|-----------------|----------------------|
| SSH        | 22    | Your IP only    | SSH access           |
| HTTP       | 80    | 0.0.0.0/0       | Caddy HTTP → HTTPS   |
| HTTPS      | 443   | 0.0.0.0/0       | Caddy HTTPS          |

> **Do NOT expose port 8080 publicly.** Caddy will reverse-proxy to it internally.

### Allocate Elastic IP

1. Go to **EC2 → Elastic IPs → Allocate**
2. Associate it with your instance
3. Note the IP (e.g., `54.123.45.67`) — this won't change on reboot

### SSH into EC2

```bash
chmod 400 your-key.pem
ssh -i your-key.pem ubuntu@54.123.45.67
```

---

## 5. Install Docker & Docker Compose on EC2

```bash
# Update packages
sudo apt update && sudo apt upgrade -y

# Install Docker
sudo apt install -y docker.io docker-compose-plugin

# Add your user to the docker group (no sudo needed for docker commands)
sudo usermod -aG docker $USER

# Log out and back in for group change to take effect
exit
# SSH back in
ssh -i your-key.pem ubuntu@54.123.45.67

# Verify
docker --version
docker compose version
```

---

## 6. Deploy Backend to EC2

### Upload files

From your **local machine**, upload the project:

```bash
# Option A: Git clone (recommended)
# Push your code to GitHub/GitLab first (secrets are .gitignore'd)
ssh -i your-key.pem ubuntu@54.123.45.67
git clone https://github.com/YOUR_USERNAME/Flags-Guesser.git
cd Flags-Guesser

# Option B: SCP the files directly
scp -i your-key.pem -r /path/to/Flags-Guesser ubuntu@54.123.45.67:~/
```

### Upload secrets (not in git)

```bash
# Upload Firebase service account key
scp -i your-key.pem /path/to/serviceaccount.json ubuntu@54.123.45.67:~/Flags-Guesser/

# The docker-compose.yml mounts it into the container automatically
```

### Configure production environment

On the EC2 instance, edit `docker-compose.yml` with your real secrets:

```bash
cd ~/Flags-Guesser
nano docker-compose.yml
```

Update these values:
```yaml
environment:
  ENV: PROD
  PORT: "8080"
  MONGODB_CONNECTION_URL: "mongodb+srv://sharmaurvik:<NEW_PASSWORD>@geonerds-cluster.oszyt57.mongodb.net/?appName=GeoNerds-Cluster"
  REDIS_ADDR: "redis:6379"
  REDIS_PASSWORD: ""
  GOOGLE_APPLICATION_CREDENTIALS: "/app/serviceaccount.json"
  ALLOWED_ORIGINS: "https://geonerds.vercel.app,https://www.geonerds.vercel.app"
```

> Replace `geonerds.vercel.app` with your actual Vercel domain once you know it.

### Build and start

```bash
# Build the Docker image and start everything
docker compose up --build -d

# Check logs
docker compose logs -f server

# You should see:
# 🌍 GeoNerd server listening on :8080
# ✅ Connected to MongoDB
# ✅ Connected to Redis
```

### Verify backend is running

```bash
# From the EC2 instance itself
curl http://localhost:8080/api/check-username?username=test

# Should return JSON (not an error page)
```

---

## 7. Set Up Caddy for HTTPS + WebSocket

Caddy automatically provisions free Let's Encrypt HTTPS certificates and handles renewal. It also transparently proxies WebSocket connections.

### Install Caddy on EC2

```bash
sudo apt install -y debian-keyring debian-archive-keyring apt-transport-https curl

curl -1sLf 'https://dl.cloudsmith.io/public/caddy/stable/gpg.key' | sudo gpg --dearmor -o /usr/share/keyrings/caddy-stable-archive-keyring.gpg

curl -1sLf 'https://dl.cloudsmith.io/public/caddy/stable/debian.deb.txt' | sudo tee /etc/apt/sources.list.d/caddy-stable.list

sudo apt update
sudo apt install -y caddy
```

### Configure Caddy

```bash
sudo nano /etc/caddy/Caddyfile
```

Replace the entire file with:

```caddyfile
api.geonerds.com {
    # Reverse proxy all traffic to the Go backend
    reverse_proxy localhost:8080

    # Optional: increase timeouts for WebSocket connections
    # Caddy handles WebSocket transparently (detects Upgrade headers)
}
```

> Replace `api.geonerds.com` with your actual domain/subdomain for the backend API.

### Start Caddy

```bash
# Reload with new config
sudo systemctl reload caddy

# Check status
sudo systemctl status caddy

# Check logs if there are issues
sudo journalctl -u caddy --no-pager -n 50
```

Caddy will:
1. Listen on ports 80 and 443
2. Automatically get a Let's Encrypt TLS certificate for `api.geonerds.com`
3. Redirect HTTP → HTTPS
4. Proxy all requests (including WebSocket `/ws`) to `localhost:8080`

### Verify HTTPS is working

```bash
# From your local machine (after DNS is set up — step 8)
curl https://api.geonerds.com/api/check-username?username=test
```

---

## 8. DNS Setup

You need one DNS record for the backend:

| Type | Name                  | Value              | TTL  |
|------|-----------------------|--------------------|------|
| A    | `api.geonerds.com`    | `54.123.45.67`     | 300  |

> Replace `54.123.45.67` with your EC2 Elastic IP.

### Where to set this:

- **If you own `geonerds.com`**: Go to your domain registrar (Namecheap, Cloudflare, GoDaddy, etc.) → DNS settings → Add the A record
- **If using a subdomain of another domain**: Same process, just use the subdomain (e.g., `api.myexistingdomain.com`)

### Wait for propagation

```bash
# Check if DNS has propagated
dig api.geonerds.com +short
# Should return your Elastic IP
```

DNS usually propagates within 5-15 minutes, but can take up to 48 hours.

**After DNS is live**, restart Caddy so it can obtain the TLS certificate:

```bash
sudo systemctl restart caddy
```

---

## 9. Deploy Frontend to Vercel

### Connect your repository

1. Go to [vercel.com](https://vercel.com) → **New Project**
2. Import your GitHub repository
3. Configure:
   - **Framework Preset**: Next.js
   - **Root Directory**: `frontend/geonerds` (click "Edit" to set this!)
   - **Build Command**: `npm run build` (default)
   - **Output Directory**: Leave default (Vercel auto-detects Next.js)

### Set environment variables

In Vercel Dashboard → **Settings → Environment Variables**, add:

| Key                     | Value                            | Environment |
|-------------------------|----------------------------------|-------------|
| `NEXT_PUBLIC_API_BASE`  | `https://api.geonerds.com`       | Production  |
| `NEXT_PUBLIC_WS_BASE`   | `wss://api.geonerds.com`         | Production  |

> Replace `api.geonerds.com` with your actual backend domain.

### Deploy

1. Click **Deploy** (or push to `main` branch — Vercel auto-deploys)
2. Vercel will give you a URL like `geonerds.vercel.app`

### Update backend CORS

After you know the Vercel URL, go back to EC2 and update `ALLOWED_ORIGINS`:

```bash
cd ~/Flags-Guesser
nano docker-compose.yml
# Update ALLOWED_ORIGINS to include the exact Vercel URL
# e.g., ALLOWED_ORIGINS: "https://geonerds.vercel.app"

# Rebuild and restart
docker compose up --build -d
```

### Optional: Custom domain on Vercel

1. Vercel Dashboard → **Settings → Domains**
2. Add `geonerds.com` or `www.geonerds.com`
3. Follow Vercel's DNS instructions (usually a CNAME to `cname.vercel-dns.com`)
4. Update `ALLOWED_ORIGINS` on EC2 to include the custom domain

---

## 10. Post-Deployment Testing Checklist

Run through each of these to verify everything works:

### Authentication
- [ ] Sign up with Google → should create user in MongoDB
- [ ] Sign in → should load dashboard
- [ ] Set username → should work (no auth bypass in PROD)
- [ ] Log out → should clear session

### Practice Mode
- [ ] Start a practice game (any mode: flags, capitals, map)
- [ ] Answer questions → score updates
- [ ] Use browser back button → should leave room cleanly
- [ ] Start another practice → should work (no "already in a room" error)
- [ ] Practice infinite mode (QuestionsPerGame = 0) → should continue past 20+ questions

### Competitive Mode
- [ ] Join matchmaking queue → navbar shows "🔒 Match in progress"
- [ ] All nav links disabled during queue/match
- [ ] Open a second browser/incognito → join queue with another account
- [ ] Both matched → game starts
- [ ] Play through → game over screen shows correctly
- [ ] Disconnect one player (close tab) → other player sees disconnect notice, gets +5, game ends
- [ ] Match history saved for both players

### Rooms (Private)
- [ ] Create a room → get room code
- [ ] Join with code from another browser → both in room
- [ ] Start game → play through

### Map Mode
- [ ] Start map mode practice → map renders
- [ ] Countries highlight correctly → no tiny islands causing issues
- [ ] Azerbaijan and other edge cases render properly

### WebSocket
- [ ] Open browser DevTools → Network → WS tab
- [ ] Verify WebSocket connects to `wss://api.geonerds.com/ws`
- [ ] Messages flow correctly (no CORS errors in console)

### Security
- [ ] Try `curl https://api.geonerds.com/api/profile?uid=SOMEONE_ELSE` → should require auth token
- [ ] Try `curl -X POST https://api.geonerds.com/api/set-username` without auth → should 401
- [ ] CORS: open browser console on a random website, try `fetch("https://api.geonerds.com/api/check-username?username=test")` → should be blocked by CORS

### Leaderboard & Profile
- [ ] Leaderboard loads with data
- [ ] Profile page shows match history
- [ ] Profile page shows stats

---

## 11. Maintenance & Operations

### View logs

```bash
# All services
docker compose logs -f

# Just the Go server
docker compose logs -f server

# Just Redis
docker compose logs -f redis
```

### Restart after code changes

```bash
cd ~/Flags-Guesser
git pull                       # if using git
docker compose up --build -d   # rebuild & restart
```

### Monitor resources

```bash
# Docker stats (CPU, memory per container)
docker stats

# Disk usage
df -h

# Check if containers are running
docker compose ps
```

### Redis data

```bash
# Connect to Redis CLI inside the container
docker compose exec redis redis-cli

# Check GeoNerds keys
KEYS geonerd:*

# Monitor commands in real-time
MONITOR
```

### Backup MongoDB

MongoDB Atlas has automatic backups. To manually export:

```bash
# Install mongodump
sudo apt install -y mongodb-database-tools

# Dump
mongodump --uri="mongodb+srv://sharmaurvik:<PASSWORD>@geonerds-cluster.oszyt57.mongodb.net/GeoNerds" --out=./backup-$(date +%Y%m%d)
```

### SSL Certificate Renewal

Caddy handles this **automatically**. Certificates are renewed ~30 days before expiry. No action needed.

### Updating ALLOWED_ORIGINS

If you add new frontend domains, update `ALLOWED_ORIGINS` in `docker-compose.yml` and restart:

```bash
docker compose up -d  # no --build needed if only env vars changed
```

> Actually, since env vars are in `docker-compose.yml`, you DO need to recreate the container:
> ```bash
> docker compose down && docker compose up -d
> ```

---

## Quick Reference: Architecture

```
┌───────────────────┐     HTTPS/WSS     ┌──────────────────────────┐
│   Vercel (CDN)    │ ────────────────►  │  EC2 Instance            │
│                   │                    │                          │
│  Next.js Frontend │                    │  ┌──────┐   ┌─────────┐ │
│  geonerds.vercel  │                    │  │Caddy │──►│Go Server│ │
│  .app             │                    │  │:443  │   │:8080    │ │
└───────────────────┘                    │  └──────┘   └────┬────┘ │
                                         │                  │      │
                                         │           ┌──────┴────┐ │
                                         │           │  Redis    │ │
                                         │           │  :6379    │ │
                                         │           └───────────┘ │
                                         └──────────────┬──────────┘
                                                        │
                                              ┌─────────┴─────────┐
                                              │  MongoDB Atlas    │
                                              │  (Cloud)          │
                                              └───────────────────┘
```

---

## Troubleshooting

### "WebSocket connection failed" in browser console
- Check `NEXT_PUBLIC_WS_BASE` is set to `wss://api.geonerds.com` (not `ws://`)
- Check EC2 Security Group allows port 443
- Check Caddy is running: `sudo systemctl status caddy`
- Check backend is running: `docker compose ps`

### "CORS error" in browser console
- Verify `ALLOWED_ORIGINS` in `docker-compose.yml` includes your exact Vercel URL
- No trailing slash! ✅ `https://geonerds.vercel.app` ❌ `https://geonerds.vercel.app/`
- Restart the backend after changing: `docker compose down && docker compose up -d`

### "Cannot connect to MongoDB"
- Check MongoDB Atlas Network Access includes your EC2 Elastic IP
- Check the connection string password is correct
- Test from EC2: `mongosh "mongodb+srv://sharmaurvik:<PASSWORD>@geonerds-cluster.oszyt57.mongodb.net/GeoNerds"`

### "Firebase auth failed" in PROD
- Ensure `serviceaccount.json` exists at the project root on EC2
- Ensure `docker-compose.yml` volume mount is correct: `./serviceaccount.json:/app/serviceaccount.json:ro`
- Check logs: `docker compose logs server | grep -i firebase`

### Caddy can't get TLS certificate
- DNS must resolve to the EC2 Elastic IP first
- Ports 80 AND 443 must be open in the Security Group
- Check: `dig api.geonerds.com +short` → should return your Elastic IP

### Practice mode "already in a room" error
- This should be fixed (practice cleanup on leave). If it still happens:
- The footer tip tells users to refresh. Refreshing clears the WebSocket connection.
- Check server logs for `CleanupRoom` calls: `docker compose logs server | grep -i cleanup`
