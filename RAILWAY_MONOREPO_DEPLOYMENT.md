# BRM5 Faction Hub - Railway Monorepo Deployment Guide

Complete guide for deploying the entire BRM5 Faction Hub monorepo to Railway.

## Overview

This monorepo contains three services that deploy together:

| Service | Technology | Port | Purpose |
|---------|-----------|------|---------|
| **API** | Go + Gin | 8080 | REST API backend |
| **Bot** | Node.js + Discord.js | - | Discord bot service |
| **Web** | Next.js + React | 3000 | Web dashboard frontend |
| **Database** | PostgreSQL 16 | 5432 | Shared database |

All services share a single PostgreSQL database and communicate via internal network.

## Prerequisites

- Railway account (https://railway.app)
- GitHub repository connected to Railway
- Discord Bot token from Discord Developer Portal
- Clerk authentication keys (if using Clerk)

## Deployment Architecture

```
GitHub Repository (monorepo)
        ↓
Railway Project (detects docker-compose.yml)
        ↓
Docker Build (builds all services)
        ↓
Running Services:
  - PostgreSQL (database)
  - Go API (http://api:8080 internally)
  - Discord Bot (connects to API)
  - Next.js Web (http://web:3000 internally)
  
External Access:
  - API: https://brm5-main-app-production.up.railway.app (or custom domain)
  - Web: https://web-domain.railway.app (or custom domain)
```

## Step 1: Railway Project Setup

### Create Project
1. Go to [railway.app](https://railway.app)
2. Click "Create New Project"
3. Connect your GitHub repository (BRM5-Discord-Bot)
4. Select repository and authorize Railway

### Verify Project
1. Railway detects `docker-compose.yml` at root
2. Railway detects `railway.json` for configuration
3. Should show 4 services to build:
   - `api` (Dockerfile at apps/api/)
   - `bot` (Dockerfile at apps/bot/)
   - `web` (Dockerfile at apps/web/)
   - `postgres` (Pre-built image)

## Step 2: Configure Environment Variables

In Railway Dashboard → Variables tab, set all variables from `.env.railway`:

### 1. Database Password (CRITICAL)
```
DATABASE_PASSWORD=<generate strong password>
POSTGRES_PASSWORD=<same as DATABASE_PASSWORD>
```

### 2. Authentication Secrets (CRITICAL)
```
# Generate JWT_SECRET with: openssl rand -hex 32
JWT_SECRET=<output from openssl>

# Copy from your Next.js deployment
NEXTAUTH_SECRET=<from Next.js backend>

# Generate secure random string for bot API key
BOT_API_KEY=<secure random string>
```

### 3. Discord Bot Configuration
```
DISCORD_TOKEN=<from Discord Developer Portal>
DISCORD_CLIENT_ID=<from Discord Developer Portal>
DISCORD_CLIENT_SECRET=<from Discord Developer Portal>
```

### 4. API Domain Configuration
```
# For railway.app domain:
NEXTAUTH_URL=https://brm5-main-app-production.up.railway.app
ALLOWED_ORIGINS=https://brm5-main-app-production.up.railway.app

# Or for custom domain:
NEXTAUTH_URL=https://your-custom-domain.com
ALLOWED_ORIGINS=https://your-custom-domain.com,https://web-domain.your-custom-domain.com
```

### 5. Stripe Configuration (if using billing)
```
STRIPE_SECRET_KEY=sk_live_...
STRIPE_WEBHOOK_SECRET=whsec_...
STRIPE_PRICE_PRO=price_...
STRIPE_PRICE_ENTERPRISE=price_...
```

### 6. Clerk Configuration (if using Clerk auth)
```
NEXT_PUBLIC_CLERK_PUBLISHABLE_KEY=pk_live_...
CLERK_SECRET_KEY=sk_live_...
```

### 7. Optional Settings
```
APP_ENV=production
NODE_ENV=production
LOG_LEVEL=info
API_TOKEN_EXPIRATION=15
```

## Step 3: Deploy

### Automatic Deploy
Railway automatically builds and deploys when you push to your connected branch:

1. Push code to GitHub (main branch or connected branch)
2. Railway detects changes
3. Starts building services (takes 5-10 minutes):
   - Builds Go API binary
   - Builds Node.js bot
   - Builds Next.js application
   - PostgreSQL automatically deployed
4. Services start in dependency order (postgres → api → bot/web)

### Monitor Build Progress
1. Go to Railway Dashboard
2. Click "Deployments" tab
3. Watch build status in real-time
4. Logs show each service's build output

### Manual Deploy
To redeploy the same version:
1. Click "⋮" menu on a deployment
2. Select "Redeploy"
3. Services rebuild and restart

## Step 4: Verify Deployment

### Check Service Status
```bash
# API Health Check
curl https://brm5-main-app-production.up.railway.app/api/v1/health

# Expected response:
# {"success":true,"message":"Service is healthy"}
```

### View Logs
1. Railway Dashboard → Logs tab
2. Filter by service (api, bot, web, postgres)
3. Check for startup errors

### Check Services
1. Railway Dashboard → Services → API
   - Status should be "Running"
   - Greenlight on top-right
2. Repeat for bot, web, postgres

## Troubleshooting

### Build Fails

**Go API build fails:**
- Check for compilation errors in `apps/api/`
- Verify `go.mod` and `go.sum` are committed
- Check Railway logs for specific error

**Node.js builds fail (bot or web):**
- Check for missing dependencies in `package.json`
- Verify `npm install` works locally
- Check for TypeScript compilation errors

### Services won't start

**"Container exited":**
1. Check Logs tab for error message
2. Common issues:
   - Missing environment variables
   - Database connection failed
   - Port already in use

**API can't connect to database:**
- Verify DATABASE_PASSWORD is set
- Check postgres service is "Running"
- Try restarting postgres service

**Bot won't connect to API:**
- Verify DISCORD_TOKEN is correct
- Check API service is healthy first
- Verify API_URL in bot env (should be `http://api:8080`)

**Web won't start:**
- Check Next.js build logs in Railway
- Verify NEXT_PUBLIC_API_URL is set
- Check NODE_ENV doesn't have typos

### Slow builds

- First build takes longer (downloads dependencies)
- Subsequent builds faster (cached layers)
- Check Railway resource limits (may need to scale)

### Database connection timeout

```
Error: connect ETIMEDOUT at PostgresError
```

Solutions:
1. Wait 60 seconds for postgres to fully start
2. Check DATABASE_PASSWORD matches POSTGRES_PASSWORD
3. Verify DATABASE_SSLMODE=require (Railway requires SSL)
4. Check postgres service is Running

## Production Configuration

### Domain Setup

#### With Railway Domain
- API: `https://brm5-main-app-production.up.railway.app`
- Web: `https://web-env-name.railway.app`
- Use as-is, no additional setup needed

#### With Custom Domain
1. Railway Dashboard → API service → Settings
2. Click "Domain"
3. Add custom domain (e.g., `api.factionhub.io`)
4. Follow DNS instructions (add CNAME record)
5. Repeat for other services (web, etc.)

### CORS Configuration

Default in `.env.railway`:
```
ALLOWED_ORIGINS=https://brm5-main-app-production.up.railway.app,https://app.factionhub.io
```

If you have multiple frontend domains:
```
ALLOWED_ORIGINS=https://domain1.com,https://domain2.com,https://domain3.com
```

Update in Railway Variables → change value → services auto-restart.

### Database Backups

1. Railway Dashboard → PostgreSQL service
2. Click "Backups" tab
3. Railway automatically backs up daily
4. Download backup if needed
5. Set retention period (default: 7 days)

### Monitoring

Enable in Railway:
1. Dashboard → Settings → Notifications
2. Add email for: build failures, deploy failures
3. Optional: Add webhooks for custom monitoring

External tools:
- **Sentry** for error tracking (add via integration)
- **DataDog** for metrics (add via integration)
- **Logtail** for centralized logging (add via integration)

## Service Communication (Internal Network)

Services can reach each other via internal hostnames:

| Service | Internal URL | Usage |
|---------|-------------|-------|
| API | `http://api:8080` | Bot and web connect here |
| Web | `http://web:3000` | For internal testing |
| PostgreSQL | `postgresql://user:pass@postgres:5432/dbname` | All services |

Example from bot service:
```typescript
// API_URL env var should be: http://api:8080
const response = await fetch(`${process.env.API_URL}/api/v1/events`);
```

## Updating the Deployment

### Code Changes
1. Make changes locally
2. Commit to git
3. Push to GitHub
4. Railway auto-detects and rebuilds
5. Services restart with new code

### Environment Variables
1. Railway Dashboard → Variables tab
2. Change variable value
3. Services automatically restart
4. No rebuild needed

### Dockerfile Changes
1. Edit `apps/api/Dockerfile`, `apps/bot/Dockerfile`, or `apps/web/Dockerfile`
2. Commit and push
3. Railway detects and rebuilds that service
4. Service restarts with new Dockerfile

## Scaling & Performance

### Increase Resources
1. Railway Dashboard → API service
2. Click "Scale" (top-right)
3. Increase CPU/RAM as needed
4. Service restarts with new resources

### Database Optimization
1. Monitor queries in PostgreSQL logs
2. Add indexes if needed
3. Consider read replicas for heavy load

### Caching Layer
1. Add Redis: Railway → "+ New" → "Database" → "Redis"
2. API can use Redis for session/cache
3. Add REDIS_URL to environment variables

## Rollback to Previous Version

If new deployment has issues:

1. Go to Railway Dashboard → Deployments
2. Find last working deployment
3. Click "⋮" → "Redeploy"
4. Services rollback to that version
5. All code and dependencies reverted

## Emergency Shutdown

If needed to stop all services:

1. Railway Dashboard → API service
2. Click "⋮" → "Remove"
3. Repeat for bot, web services
4. PostgreSQL stays running (preserve data)

To restart: Click "+" → select service from history → redeploy

## Support & Resources

- [Railway Documentation](https://docs.railway.app/)
- [Docker Compose Reference](https://docs.docker.com/compose/compose-file/)
- [Go Deployment Guide](https://golang.org/doc/deployment)
- [Next.js Production Guide](https://nextjs.org/docs/deployment/introduction)
- [Discord.js Documentation](https://discord.js.org/)

## Next Steps

1. Configure all environment variables in Railway
2. Push to GitHub to trigger first build
3. Monitor build progress in Deployments tab
4. Verify all services are running
5. Test API endpoint (`/api/v1/health`)
6. Configure custom domains if needed
7. Set up monitoring and backups

## Quick Checklist

- [ ] Railway project created and GitHub connected
- [ ] All environment variables configured in Railway
- [ ] First deployment building (check Deployments tab)
- [ ] PostgreSQL shows "Running"
- [ ] API shows "Running"
- [ ] Bot shows "Running" 
- [ ] Web shows "Running"
- [ ] API health check returns success
- [ ] Discord OAuth configured for production domain
- [ ] Custom domain set up (if applicable)
- [ ] Monitoring/backups configured
- [ ] Team members have Railway access
