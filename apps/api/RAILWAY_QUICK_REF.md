# Railway Quick Reference

## First Time Setup

```bash
# 1. Generate secure JWT_SECRET
openssl rand -hex 32

# 2. Get your DATABASE_URL from Railway PostgreSQL service
# Found in: Railway Dashboard → PostgreSQL → Variables tab

# 3. Add these to Railway Variables tab:
APP_ENV=production
SERVER_PORT=8080
JWT_SECRET=<from openssl above>
NEXTAUTH_SECRET=<from Next.js>
BOT_API_KEY=<secure random>
ALLOWED_ORIGINS=https://brm5-main-app-production.up.railway.app
DATABASE_URL=<auto from Railway PostgreSQL>
```

## Common Operations

### Check Deployment Status
1. Railway Dashboard → Deployments
2. Look for most recent deployment
3. Status: "Building", "Deploying", or "Running"

### View Logs
1. Railway Dashboard → Logs
2. Filter by service (API)
3. Shows real-time output and errors

### Restart Service
1. Railway Dashboard → API service
2. Click "⋮" menu → "Restart"
3. Service will re-run with same environment variables

### Update Environment Variable
1. Railway Dashboard → Variables tab
2. Find the variable, click to edit
3. Change value and save
4. **Service restarts automatically**

### Add New Variable
1. Railway Dashboard → Variables tab
2. Click "+ New variable"
3. Enter key and value
4. **Service restarts automatically**

### Connect to PostgreSQL Directly

```bash
# Get connection details from Railway PostgreSQL service
# Use DATABASE_URL or individual components

psql "postgresql://user:password@host:port/dbname"

# Or manually with components:
psql -h host -p 5432 -U user -d dbname
# Enter password when prompted
```

### Backup Database
1. Railway Dashboard → PostgreSQL → Backups
2. Click "Create backup"
3. Backups stored for retention period
4. Download if needed

### Monitor Service Health
```bash
# Check if API is running
curl https://brm5-main-app-production.up.railway.app/api/v1/health

# Expected: {"success":true,"message":"Service is healthy"}
```

### View Service Metrics
1. Railway Dashboard → Metrics tab
2. See CPU, memory, disk usage
3. Check error rates if performance issues

## Deployment Troubleshooting

### Service won't start
- Check Logs tab for startup errors
- Verify all required environment variables are set
- Check DATABASE_URL is valid
- Verify Dockerfile builds locally: `docker build -t test .`

### High latency/slow responses
- Check database query performance
- Monitor metrics for CPU/memory spikes
- Consider scaling to more instances
- Check CORS headers aren't blocking frontend requests

### Database connection errors
- Verify DATABASE_URL in Variables
- Check PostgreSQL service is "Running"
- Ensure SSL mode settings match (Railway requires SSL)
- Test connection locally if possible

### 502/503 errors
- Wait 30-60 seconds after deployment (warmup)
- Check service health endpoint
- Review deployment logs for crashes
- Verify all environment variables are set

## Environment Variables Reference

| Variable | Required | Example | Notes |
|----------|----------|---------|-------|
| DATABASE_URL | Yes* | postgresql://... | From Railway PostgreSQL or individual vars |
| JWT_SECRET | Yes | (random hex) | Generate with openssl |
| NEXTAUTH_SECRET | Yes | (from frontend) | Must match frontend |
| BOT_API_KEY | Yes | (random string) | For Discord bot endpoints |
| APP_ENV | Yes | production | Use "production" for Railway |
| SERVER_PORT | No | 8080 | Default is usually fine |
| ALLOWED_ORIGINS | Yes | https://domain.com | Comma-separated for multiple |
| STRIPE_SECRET_KEY | No | sk_live_... | Only if using billing |
| STRIPE_WEBHOOK_SECRET | No | whsec_... | Only if using billing |
| STRIPE_PRICE_PRO | No | price_... | Only if using billing |
| STRIPE_PRICE_ENTERPRISE | No | price_... | Only if using billing |

*Either DATABASE_URL OR (DATABASE_HOST + DATABASE_PORT + DATABASE_USER + DATABASE_PASSWORD + DATABASE_DBNAME + DATABASE_SSLMODE)

## Git & Deployment Flow

```
Local Branch (main)
        ↓ (git push)
GitHub Repository
        ↓ (webhook)
Railway Build
        ↓ (if successful)
Railway Deployment
        ↓
Running Service at https://brm5-main-app-production.up.railway.app
```

- Every push to configured branch auto-deploys
- Check Deployments tab to see build/deploy status
- Typical time: 2-5 minutes from push to live

## Useful Railway Dashboard Paths

- **Overview**: `/dashboard` - Main service status
- **Logs**: `/dashboard` → Logs tab - Real-time output
- **Variables**: `/dashboard` → Settings → Variables - Environment config
- **Deployments**: `/dashboard` → Deployments - Build/deploy history
- **Metrics**: `/dashboard` → Metrics - CPU, memory, requests
- **Integrations**: `/dashboard` → Integrations - GitHub, monitoring tools
- **Settings**: `/dashboard` → Settings - Domain, advanced options

## Emergency Procedures

### Service is down
1. Check Logs for errors
2. Check Variables are set correctly
3. Click "Restart" → Try deploying last working commit

### Database is overloaded
1. Check query performance
2. Consider scaling PostgreSQL: Railway Dashboard → PostgreSQL → Scale
3. Check for connection leaks in code

### Need to rollback
1. Go to Deployments tab
2. Find previous working deployment
3. Click "Redeploy" on that version
4. Service reverts to that code/environment

## Monitoring & Alerts

### Enable in Railway
1. Dashboard → Settings → Notifications
2. Configure: builds fail, deployments fail
3. Add email or webhook

### External Monitoring (Optional)
- Sentry for error tracking
- DataDog for metrics
- New Relic for APM
- Logtail for log aggregation

All integrate via environment variables or integration tabs.
