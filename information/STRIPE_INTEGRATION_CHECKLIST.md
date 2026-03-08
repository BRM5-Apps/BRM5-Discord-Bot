# Stripe Billing - Integration Checklist

## Pre-Deployment Tasks

### Configuration Setup
- [ ] Create Stripe account and enable test mode
- [ ] Generate API keys:
  - [ ] Secret key → `STRIPE_SECRET_KEY` env var
  - [ ] Publishable key → frontend env var
- [ ] Create two price objects in Stripe:
  - [ ] Pro tier ($9.99/month) → `STRIPE_PRICE_PRO` env var
  - [ ] Enterprise tier ($29.99/month) → `STRIPE_PRICE_ENTERPRISE` env var
- [ ] Retrieve webhook signing secret → `STRIPE_WEBHOOK_SECRET` env var
- [ ] Set webhook endpoint URL: `https://api.faction-hub.com/api/v1/billing/webhook`
  - [ ] Enable events: `checkout.session.completed`, `customer.subscription.updated`, `customer.subscription.deleted`, `invoice.payment_failed`

### Dependencies
- [ ] Add to `go.mod`: `github.com/stripe/stripe-go/v76`
- [ ] Run `go mod download` to cache dependency
- [ ] Verify compilation: `go build ./cmd/server`

### Database Migration
- [ ] Create migration file: `migrations/YYYYMMDDHHMMSS_create_subscriptions_table.sql`
- [ ] Add Subscription table (see schema in STRIPE_BILLING_IMPLEMENTATION.md)
- [ ] Run migrations on staging: `go-migrate`
- [ ] Verify subscription table exists

### Service Wiring (main.go / routes.go)
- [ ] Create BillingService instance:
  ```go
  billingService := service.NewBillingService(
      billingRepo, 
      factionRepo, 
      cfg,
  )
  ```
- [ ] Create FeatureGate instance:
  ```go
  featureGate := service.NewFeatureGate(billingRepo)
  ```
- [ ] Pass to BillingHandler:
  ```go
  billingHandler := handler.NewBillingHandler(billingService, logger)
  ```
- [ ] Register routes in routes.go (already in template)

### Frontend Integration
- [ ] Import Stripe.js SDK in Next.js layout
- [ ] Create billing page component
- [ ] Build upgrade flow:
  ```
  User clicks "Upgrade" 
  → POST /api/v1/billing/checkout 
  → Redirect to session.url 
  → Stripe Checkout 
  → Redirect to success_url with session_id
  ```
- [ ] Display current tier on dashboard
- [ ] Show tier limits and usage (members, event types, hubs)

### Member Limit Enforcing
- [ ] In FactionUserService.AddMember:
  ```go
  memberCount := // get current member count
  if err := featureGate.CheckMemberLimit(ctx, factionID, memberCount); err != nil {
      return nil, err
  }
  ```
- [ ] Return to user: "Member limit reached. Upgrade to Pro."

### Event Type Limit Enforcing
- [ ] In EventTypeService.Create:
  ```go
  eventTypeCount := // get current count for faction
  if err := featureGate.CheckEventTypeLimit(ctx, factionID, eventTypeCount); err != nil {
      return nil, err
  }
  ```
- [ ] Return to user: "Event type limit reached for Free tier. Upgrade to Pro."

### Hub Access Enforcing
- [ ] In FactionHubService.Create:
  ```go
  if err := featureGate.CheckHubAccess(ctx, factionID); err != nil {
      return nil, err
  }
  ```
- [ ] Return to user: "Hubs require Pro subscription. Upgrade now."

### Hub Limit Enforcing
- [ ] In FactionHubService.Create:
  ```go
  hubCount := // get current hub count for faction
  if err := featureGate.CheckHubLimit(ctx, factionID, hubCount); err != nil {
      return nil, err
  }
  ```

### Template Access Enforcing
- [ ] In TemplateService.Create:
  ```go
  // Determine if template is premium
  templateType := "basic" // or "premium"
  if err := featureGate.CheckTemplateAccess(ctx, factionID, templateType); err != nil {
      return nil, err
  }
  ```

### Testing
- [ ] Unit tests for all FeatureGate checks
- [ ] Integration test: Checkout → Webhook → Subscription created
- [ ] Load test webhook endpoint with 1000 events/sec
- [ ] Test Stripe test mode cards:
  - [ ] Success: 4242 4242 4242 4242
  - [ ] Decline: 4000 0000 0000 0002
  - [ ] 3D Secure: 4000 0025 0000 3155

### Monitoring & Alerting
- [ ] Set up logging for webhook failures
- [ ] Alert on webhook processing latency > 5 seconds
- [ ] Monitor Stripe API errors
- [ ] Log all tier limit rejections for analytics

### Documentation
- [ ] Document API endpoints in Swagger/OpenAPI
- [ ] Create "Upgrade" button guide for frontend team
- [ ] Document tier limits in user docs
- [ ] Create troubleshooting guide for support team

### Staging Deployment
- [ ] Deploy to staging environment
- [ ] Configure Stripe test keys in staging env vars
- [ ] Run smoke tests:
  - [ ] Create checkout session
  - [ ] Receive and process mock webhook
  - [ ] Verify subscription created in database
- [ ] Test tier enforcement:
  - [ ] Try to create 4th event type in Free tier (should fail)
  - [ ] Upgrade to Pro, retry (should succeed)

### Production Deployment
- [ ] Update production env vars with live Stripe keys
- [ ] Configure production webhook endpoint in Stripe dashboard
- [ ] Deploy to production
- [ ] Verify webhook endpoint health: `GET /api/v1/health`
- [ ] Monitor first 24 hours for errors
- [ ] Announce billing feature to user base

## Post-Deployment Validation

- [ ] Users can create checkout sessions
- [ ] Stripe webhooks are being received and processed
- [ ] Subscriptions appear in database with correct tier
- [ ] Feature limits are enforced correctly:
  - [ ] Free tier still allows 50 members
  - [ ] Pro tier allows 500 members
  - [ ] Free tier blocks 4th event type
  - [ ] Pro tier allows unlimited event types
  - [ ] Free tier blocks hub creation
  - [ ] Pro tier allows 1 hub
  - [ ] Enterprise allows unlimited hubs
- [ ] Logs show successful webhook processing
- [ ] No errors in application logs

## Rollback Plan

If critical issues occur:

1. **Stop checkout creation**: Remove `/api/v1/billing/checkout` endpoint temporarily
2. **Disable webhook processing**: Add feature flag to ignore webhooks
3. **Default to Free tier**: Make FeatureGate return "free" for all queries
4. **Communicate downtime**: Notify users of billing feature temporary unavailability
5. **Investigate issues** in staging environment
6. **Re-enable gradually**:
   - Enable webhook processing first
   - Test with small subset of users
   - Gradually enable checkout for all users

## Ongoing Maintenance

- [ ] Monthly review of webhook success rate
- [ ] Quarterly audit of Stripe event log
- [ ] Review Stripe billing report for trends
- [ ] Monitor failed payment events and contact users
- [ ] Update Stripe SDK when new versions released
- [ ] Review and adjust tier pricing based on market feedback
