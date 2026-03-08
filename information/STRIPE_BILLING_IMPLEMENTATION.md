# Stripe Billing Implementation for Faction Hub

## Overview

Complete Stripe subscription management system with three-tier pricing model and feature gating.

---

## Tier Specifications

### Free Tier
- **Cost**: $0/month
- **Member Limit**: 50 members
- **Event Types**: 3 custom event types
- **Hubs**: No hub access
- **Templates**: Basic templates only (text, embed, container)
- **Features**:
  - Core event management
  - Basic RSVP system
  - Standard Discord notifications

### Pro Tier ($9.99/month)
- **Member Limit**: 500 members
- **Event Types**: Unlimited
- **Hubs**: 1 hub access
- **Templates**: All templates including premium
- **Features**:
  - Everything in Free
  - Advanced event statistics
  - Hub management
  - Custom template library
  - Email notifications

### Enterprise Tier ($29.99/month)
- **Member Limit**: Unlimited
- **Event Types**: Unlimited
- **Hubs**: Unlimited hubs
- **Templates**: All templates
- **Features**:
  - Everything in Pro
  - Multiple organizations/hubs
  - Priority support
  - Custom integrations
  - Dedicated support channel

---

## Implementation Components

### 1. Models

**models/subscription.go** - NEW
```go
type Subscription struct {
    ID                  uuid.UUID
    FactionID          *uuid.UUID  // FK to Faction (nullable for hub subscriptions)
    FactionHubID       *uuid.UUID  // FK to FactionHub (nullable for faction subscriptions)
    StripeCustomerID   string      // Unique Stripe customer ID
    StripeSubID        string      // Unique Stripe subscription ID
    StripePriceID      string      // Current Stripe price ID
    Tier               string      // free, pro, enterprise
    Status             string      // active, past_due, canceled, unpaid
    CurrentPeriodStart time.Time
    CurrentPeriodEnd   time.Time
    CreatedAt          time.Time
    UpdatedAt          time.Time
}
```

**models/subscription.go:GetTierLimits()**
```go
// Returns tier-specific limits
type TierLimits struct {
    MaxMembers      int  // -1 = unlimited
    MaxEventTypes   int  // -1 = unlimited
    MaxHubs         int  // -1 = unlimited
    TemplateAccess  bool // premium templates enabled
    HubAccess       bool // hub features enabled
    PrioritySupport bool
}
```

### 2. Services

**service/billing_service.go** - UPDATED
```go
type BillingService interface {
    CreateCheckoutSession(ctx, factionID uuid.UUID, tier, successURL, cancelURL string) (*CheckoutSession, error)
    HandleWebhook(ctx, payload, signature string) error
    GetSubscription(ctx, factionID uuid.UUID) (*SubscriptionView, error)
}
```

**Implementation Details**:
- Uses stripe-go SDK (`github.com/stripe/stripe-go/v76`)
- Webhook signature verification using Stripe's webhook header
- Event handling for:
  - `checkout.session.completed` - Create/update subscription
  - `customer.subscription.updated` - Update tier/status
  - `customer.subscription.deleted` - Downgrade to free
  - `invoice.payment_failed` - Mark as past_due

**service/feature_gate.go** - NEW
```go
type FeatureGate struct {
    billingRepo repository.BillingRepository
}

// Methods for feature access control:
CheckMemberLimit(ctx, factionID uuid.UUID, currentCount int) error
CheckEventTypeLimit(ctx, factionID uuid.UUID, currentCount int) error
CheckHubAccess(ctx, factionID uuid.UUID) error
CheckHubLimit(ctx, factionID uuid.UUID, currentCount int) error
CheckTemplateAccess(ctx, factionID uuid.UUID, templateType string) error
GetFactionTier(ctx, factionID uuid.UUID) (string, error)
GetHubTier(ctx, hubID uuid.UUID) (string, error)
```

### 3. Repositories

**repository/billing_repository.go** - UPDATED
```go
type BillingRepository interface {
    GetSubscriptionByFactionID(ctx, factionID uuid.UUID) (map[string]interface{}, error)
    GetSubscriptionByHubID(ctx, hubID uuid.UUID) (map[string]interface{}, error)
    UpsertSubscription(ctx, factionID, hubID *uuid.UUID, data map[string]interface{}) error
    UpdateSubscriptionStatus(ctx, stripeSubID, status string) error
}
```

### 4. Handlers

**handler/billing_handler.go** - UPDATED
```go
type BillingHandler struct {
    svc    service.BillingService
    logger *zap.Logger
}

Endpoints:
- GET  /api/v1/billing/subscription?faction_id=<uuid>
- POST /api/v1/billing/checkout
- POST /api/v1/billing/webhook (Stripe events)
```

### 5. Configuration

**config/config.go** - UPDATED

Add to Config struct:
```go
StripePriceProID      string // STRIPE_PRICE_PRO env var
StripePriceEnterpriseID string // STRIPE_PRICE_ENTERPRISE env var
```

Environment variables required:
```
STRIPE_SECRET_KEY=sk_live_...        # Stripe secret key
STRIPE_WEBHOOK_SECRET=whsec_...      # Stripe webhook signing secret
STRIPE_PRICE_PRO=price_...           # Stripe price ID for Pro tier
STRIPE_PRICE_ENTERPRISE=price_...    # Stripe price ID for Enterprise tier
```

---

## Database Schema

New table: `Subscription`

```sql
CREATE TABLE "Subscription" (
    id uuid PRIMARY KEY,
    faction_id uuid UNIQUE NULLABLE,
    faction_hub_id uuid UNIQUE NULLABLE,
    stripe_customer_id varchar(255) UNIQUE NOT NULL,
    stripe_subscription_id varchar(255) UNIQUE NOT NULL,
    stripe_price_id varchar(255) NOT NULL,
    tier varchar(50) NOT NULL DEFAULT 'free',
    status varchar(50) NOT NULL DEFAULT 'active',
    current_period_start timestamp NOT NULL,
    current_period_end timestamp NOT NULL,
    created_at timestamp DEFAULT now(),
    updated_at timestamp DEFAULT now(),
    
    FOREIGN KEY (faction_id) REFERENCES "Faction" (id),
    FOREIGN KEY (faction_hub_id) REFERENCES "FactionHub" (id)
);
```

---

## API Endpoints

### Create Checkout Session

```
POST /api/v1/billing/checkout
Content-Type: application/json

{
    "faction_id": "uuid",
    "tier": "pro|enterprise",
    "success_url": "https://frontend.com/success",
    "cancel_url": "https://frontend.com/cancel"
}

Response (200 OK):
{
    "session": {
        "id": "cs_...",
        "url": "https://checkout.stripe.com/..."
    }
}
```

### Get Subscription

```
GET /api/v1/billing/subscription?faction_id=uuid

Response (200 OK):
{
    "subscription": {
        "faction_id": "uuid",
        "tier": "pro|enterprise|free",
        "stripe_customer_id": "cus_...",
        "status": "active|past_due|canceled|unpaid",
        "current_period_end": 1234567890
    }
}
```

### Webhook

```
POST /api/v1/billing/webhook
Stripe-Signature: t=...,v1=...

Raw Stripe event JSON

Response (200 OK):
{
    "processed": true
}
```

---

## Webhook Events Handled

| Event | Action |
|-------|--------|
| `checkout.session.completed` | Create/update subscription record with tier |
| `customer.subscription.updated` | Update subscription tier and status |
| `customer.subscription.deleted` | Downgrade faction to free tier |
| `invoice.payment_failed` | Mark subscription as `past_due` |

---

## Usage Examples

### Check Member Limit (Service-layer)

```go
gate := service.NewFeatureGate(billingRepo)

// In member add workflow:
memberCount := 45
if err := gate.CheckMemberLimit(ctx, factionID, memberCount); err != nil {
    // Return error: member limit exceeded
}
```

### Check Hub Access (Service-layer)

```go
// In hub creation workflow:
if err := gate.CheckHubAccess(ctx, factionID); err != nil {
    // Return error: hubs require Pro+ tier
}
```

### Check Event Type Limit

```go
eventTypeCount := 3
if err := gate.CheckEventTypeLimit(ctx, factionID, eventTypeCount); err != nil {
    // Return error: event type limit exceeded for tier
}
```

---

## Security Considerations

### Webhook Signature Verification
- Uses Stripe webhook signing secret (`Stripe-Signature` header)
- Prevents unauthorized webhook processing
- All handlers must verify signature before processing

### Payment Flow
1. Frontend redirects user to Stripe Checkout URL
2. User completes payment on Stripe
3. Stripe sends webhook to `/api/v1/billing/webhook`
4. Webhook validates signature and updates subscription
5. User redirected to success_url with session_id

### Feature Access Enforcement
- Checked at service layer before operations
- Returns clear tier-based error messages
- TierLimits helper prevents code duplication

---

## Dependencies

Add to `go.mod`:

```
github.com/stripe/stripe-go/v76 v76.x.x
```

All Stripe functionality uses the official Go SDK:
- `stripe.Key = config.StripeSecret` sets API key
- `webhook.ConstructEvent()` verifies and parses webhooks
- Session and subscription APIs for managing subscriptions

---

## Testing Checklist

### Unit Tests
- [ ] BillingService.CreateCheckoutSession
  - [ ] Valid tier → generated session URL
  - [ ] Invalid tier → BadRequest error
  - [ ] Missing faction → NotFound error
  - [ ] Missing price config → BadRequest error

- [ ] BillingService.HandleWebhook
  - [ ] Valid checkout.session.completed → creates subscription
  - [ ] Valid subscription.updated → updates tier
  - [ ] Valid subscription.deleted → downgrades to free
  - [ ] Invalid signature → Forbidden error
  - [ ] Invalid payload → BadRequest error

- [ ] FeatureGate.CheckMemberLimit
  - [ ] Free tier, 50 members → success
  - [ ] Free tier, 51 members → error
  - [ ] Pro tier, 500 members → success
  - [ ] Enterprise tier, 1000+ members → success

- [ ] FeatureGate.CheckHubAccess
  - [ ] Free tier → Forbidden error
  - [ ] Pro tier → success
  - [ ] Enterprise tier → success

### Integration Tests
- [ ] Full checkout flow: CreateCheckout → Webhook → Verify subscription
- [ ] Subscription upgrade: Pro → Enterprise → verify tier
- [ ] Subscription cancellation: Active → Canceled → downgrade to free
- [ ] Failed payment: Invoice.payment_failed → past_due status

### Manual Testing (using Stripe test mode)
- [ ] Create checkout session with test card 4242 4242 4242 4242
- [ ] Verify webhook delivery in Stripe dashboard
- [ ] Test with invalid card (4000 0000 0000 0002)
- [ ] Cancel subscription in Stripe and verify downgrade

---

## Monitoring & Debugging

### Logging
- All webhook events logged with event type and faction ID
- Signature verification failures logged for security audit
- Service errors include error codes for API consumers

### Error Codes
| Code | Meaning |
|------|---------|
| `BILLING_CHECKOUT_INVALID` | Missing required fields |
| `BILLING_TIER_INVALID` | Tier not pro/enterprise |
| `BILLING_TIER_NOT_CONFIGURED` | Price ID not set in config |
| `BILLING_WEBHOOK_INVALID` | Missing payload/signature |
| `BILLING_WEBHOOK_SIGNATURE_INVALID` | Signed invalid |
| `STRIPE_SESSION_CREATION_FAILED` | Stripe API error |
| `FACTION_NOT_FOUND` | Faction missing |
| `MEMBER_LIMIT_EXCEEDED` | Too many members for tier |
| `EVENT_TYPE_LIMIT_EXCEEDED` | Too many event types for tier |
| `HUB_ACCESS_DENIED` | Hubs require Pro+ |
| `HUB_LIMIT_EXCEEDED` | Too many hubs for tier |

---

## Future Enhancements

- [ ] Invoice history and PDF download
- [ ] Usage analytics (events hosted, members, etc.)
- [ ] Automatic downgrade at period end (vs instant cancellation)
- [ ] Seat-based pricing (per member additional fee)
- [ ] Usage-based surcharge (events beyond limit)
- [ ] Team management (multiple admins per subscription
- [ ] Billing portal link (self-service updates/cancellation)
- [ ] Proration for mid-cycle upgrades/downgrades
- [ ] Discount code support
- [ ] Annual billing with discount option

---

## References

- Stripe API Docs: https://stripe.com/docs/api
- Stripe Go SDK: https://github.com/stripe/stripe-go
- Webhook Security: https://stripe.com/docs/webhooks/signatures
