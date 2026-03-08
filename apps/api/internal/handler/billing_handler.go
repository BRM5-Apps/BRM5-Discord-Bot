package handler

import (
	"io"
	"net/http"

	dtoreq "github.com/faction-hub/api/internal/dto/request"
	dtoresp "github.com/faction-hub/api/internal/dto/response"
	"github.com/faction-hub/api/internal/service"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	apiresponse "github.com/faction-hub/api/pkg/response"
	"go.uber.org/zap"
)

type BillingHandler struct {
	svc    service.BillingService
	logger *zap.Logger
}

func NewBillingHandler(svc service.BillingService, logger *zap.Logger) *BillingHandler {
	return &BillingHandler{svc: svc, logger: logger}
}

func (h *BillingHandler) RegisterRoutes(group *gin.RouterGroup) {
	group.GET("/subscription", h.GetSubscription)
	group.POST("/checkout", h.CreateCheckout)
	group.POST("/webhook", h.Webhook)
}

// GetSubscription godoc
// @Summary Get subscription details for a faction
// @Tags billing
// @Produce json
// @Param faction_id query string true "Faction ID"
// @Success 200 {object} response.Envelope
// @Failure 400 {object} response.Envelope "Invalid faction ID"
// @Failure 404 {object} response.Envelope "Subscription not found"
// @Router /api/v1/billing/subscription [get]
func (h *BillingHandler) GetSubscription(c *gin.Context) {
	factionID, err := uuid.Parse(c.Query("faction_id"))
	if err != nil {
		apiresponse.Error(c, http.StatusBadRequest, "FACTION_ID_INVALID", "invalid faction id")
		return
	}
	sub, svcErr := h.svc.GetSubscription(c.Request.Context(), factionID)
	if svcErr != nil {
		writeServiceError(c, svcErr, "BILLING_GET_FAILED", "failed to get subscription")
		return
	}
	apiresponse.Success(c, http.StatusOK, dtoresp.SubscriptionResponse{Subscription: sub})
}

// CreateCheckout godoc
// @Summary Create a Stripe Checkout Session
// @Tags billing
// @Accept json
// @Produce json
// @Param body body request.CreateCheckoutSessionRequest true "Checkout details"
// @Success 200 {object} response.Envelope
// @Failure 400 {object} response.Envelope "Invalid request"
// @Failure 404 {object} response.Envelope "Faction not found"
// @Router /api/v1/billing/checkout [post]
func (h *BillingHandler) CreateCheckout(c *gin.Context) {
	var req dtoreq.CreateCheckoutSessionRequest
	if bindErr := c.ShouldBindJSON(&req); bindErr != nil {
		apiresponse.Error(c, http.StatusBadRequest, "BILLING_BAD_REQUEST", "invalid request body")
		return
	}
	session, svcErr := h.svc.CreateCheckoutSession(c.Request.Context(), req.FactionID, req.Tier, req.SuccessURL, req.CancelURL)
	if svcErr != nil {
		writeServiceError(c, svcErr, "BILLING_CHECKOUT_FAILED", "failed to create checkout session")
		return
	}
	apiresponse.Success(c, http.StatusOK, dtoresp.CheckoutSessionResponse{Session: session})
}

// Webhook godoc
// @Summary Stripe webhook endpoint
// @Tags billing
// @Accept json
// @Produce json
// @Success 200 {object} response.Envelope
// @Failure 400 {object} response.Envelope "Invalid webhook"
// @Router /api/v1/billing/webhook [post]
func (h *BillingHandler) Webhook(c *gin.Context) {
	// Read raw request body for Stripe signature verification
	body, err := io.ReadAll(c.Request.Body)
	if err != nil {
		h.logger.Error("failed to read webhook body", zap.Error(err))
		apiresponse.Error(c, http.StatusBadRequest, "BILLING_WEBHOOK_BAD_REQUEST", "invalid payload")
		return
	}

	sig := c.GetHeader("Stripe-Signature")
	if svcErr := h.svc.HandleWebhook(c.Request.Context(), string(body), sig); svcErr != nil {
		h.logger.Error("webhook processing failed", zap.Error(svcErr))
		writeServiceError(c, svcErr, "BILLING_WEBHOOK_FAILED", "failed to process webhook")
		return
	}
	apiresponse.Success(c, http.StatusOK, gin.H{"processed": true})
}
