# Railway Deployment Guide

This guide explains how to deploy the BRM5 Faction Hub API to Railway.

## Prerequisites

- Railway account (https://railway.app)
- Git repository connected to Railway
- PostgreSQL database on Railway (provided by Railway)
- Discord Bot token & settings from your server
- API domain: `brm5-main-app-production.up.railway.app`

## Deployment Steps

### 1. Create a New Project on Railway

1. Go to [railway.app](https://railway.app)
2. Create a new project
3. Connect your GitHub repository (BRM5-Discord-Bot)
4. Select the repository and connect

### 2. Configure PostgreSQL Database

1. In Railway project, click "+ New" → "Database" → "PostgreSQL"
2. Railway will provision a PostgreSQL instance
3. The `DATABASE_URL` is automatically available as an environment variable
4. Verify in Variables tab: you should see `DATABASE_URL` like:
   ```
   postgresql://user:password@host:port/dbname
   ```

### 3. Set Environment Variables

In your Railway project dashboard, go to the **Variables** tab and add:

#### Required Variables (critical for operation)

```
APP_ENV=production
SERVER_PORT=8080

# Database - Railway automatically provides this
# DATABASE_URL=postgresql://... (auto-populated from PostgreSQL service)

# Authentication Secrets (CHANGE THESE!)
JWT_SECRET=<use: openssl rand -hex 32>
NEXTAUTH_SECRET=<from your Next.js frontend>
BOT_API_KEY=<secure random string>

# CORS - Allow your frontend domains
ALLOWED_ORIGINS=https://brm5-main-app-production.up.railway.app,https://your-frontend-domain.com

# Stripe (if using billing)
STRIPE_SECRET_KEY=sk_live_...
STRIPE_WEBHOOK_SECRET=whsec_...
STRIPE_PRICE_PRO=price_...
STRIPE_PRICE_ENTERPRISE=price_...
```

#### Optional Variables

```
API_TOKEN_EXPIRATION=15
```

### 4. Build and Deploy

1. **Initial Deploy**: Railway automatically builds and deploys when you push to your connected branch
   - It will detect the Dockerfile and use it for building
   - Build happens in Railway's infrastructure
   - Takes ~2-3 minutes for first deploy

2. **Subsequent Deploys**: Every push to your main/deploy branch triggers auto-deployment

3. **Monitor Deployment**:
   - Go to Deployments tab to see build progress
   - If build fails, check the build logs
   - If runtime fails, check the deployment logs

### 5. Verify Deployment

Check that your API is running:
```bash
curl https://brm5-main-app-production.up.railway.app/api/v1/health
```

Expected response:
```json
{
  "success": true,
  "message": "Service is healthy"
}
```

## Database Migrations

The API expects the PostgreSQL schema to exist. You have two options:

### Option A: Migrations Run on Startup (Recommended)

If your `cmd/server/main.go` calls `models.AutoMigrate(db)` on startup:
- Migrations run automatically when the server starts
- Schema is created on first deployment
- Safe for subsequent deployments (GORM only creates missing tables)

### Option B: Manual Database Setup

If you need to run migrations manually:

1. Connect to Railway PostgreSQL locally:
   ```bash
   psql "postgresql://user:password@host:port/dbname"
   ```

2. Run your migration scripts:
   ```bash
   psql -U your_user -h your_host -d your_db -f init.sql
   ```

## CORS Configuration

The API is configured to only allow requests from origins specified in `ALLOWED_ORIGINS` environment variable.

**Default for production** (from `.env.railway`):
```
ALLOWED_ORIGINS=https://brm5-main-app-production.up.railway.app,https://app.factionhub.io
```

**To Add Your Frontend**:
1. If frontend is on a different domain, add it to `ALLOWED_ORIGINS`
2. Separate multiple origins with commas, no spaces
3. Update in Railway Variables tab
4. Restart the service for changes to take effect

## Troubleshooting

### Build Fails with "go mod download" errors
- Ensure all Go dependencies are available
- Check that private repos (if any) have proper access
- Verify `go.mod` and `go.sum` are committed to git

### Database Connection Fails
1. Verify `DATABASE_URL` is set in Variables
2. Check PostgreSQL service is running (should show as "Running" in services)
3. Verify SSL mode is correct for Railway (typically `require`)
4. Check that database initialization queries can connect

### API Returns 500 errors
1. Check **Deployment logs** in Railway dashboard
2. Look for error messages in the logs
3. Common issues:
   - Missing environment variables
   - Database connection failures
   - Invalid JWT_SECRET format

### Health check endpoint returns 502/503
- Wait 30-60 seconds after deployment (warmup time)
- Check that the service is in "Running" state
- Verify `SERVER_PORT=8080` is set

## Production Considerations

### Security

1. **Secrets Management**: 
   - Never commit `.env` files with real secrets
   - Use Railway's Variables tab for all sensitive data
   - Rotate JWT_SECRET periodically

2. **Database Backups**:
   - Railway provides automatic backups
   - Configure backup retention in PostgreSQL settings
   - Test recovery procedures

3. **Monitoring**:
   - Enable monitoring in Railway dashboard
   - Set up alerts for deployment failures
   - Monitor error logs regularly

### Performance

1. **Database Connection Pooling**:
   - GORM handles this automatically
   - Monitor connection count in PostgreSQL metrics

2. **Scaling**:
   - Railway supports horizontal scaling
   - Add more instances if needed: Railway dashboard → Service → Scale

3. **Caching**:
   - Consider adding Redis cache layer for frequently accessed data
   - Add via Railway → "+ New" → "Database" → "Redis"

## Undeploying

To temporarily stop the deployment or remove it:

1. Go to Railway dashboard
2. Select your service (API)
3. Click "⋮" menu → "Remove"
4. Confirm deletion

This stops the service but keeps the configuration for re-deployment later.

## Next Steps

1. Configure frontend CORS domain (update ALLOWED_ORIGINS)
2. Set up Discord bot OAuth callbacks to point to production domain
3. Test all API endpoints against production
4. Configure monitoring and error tracking (Sentry, etc.)
5. Set up backup strategy for database

## Support & Resources

- [Railway Documentation](https://docs.railway.app/)
- [PostgreSQL on Railway](https://docs.railway.app/databases/postgresql)
- [Dockerfile Reference](https://docs.docker.com/engine/reference/builder/)
- [Go Deployment Best Practices](https://golang.org/doc/deployment)
