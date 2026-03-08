package integration_test

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/faction-hub/api/tests"
	"github.com/stretchr/testify/assert"
)

func TestAuthFlow_DiscordOAuth(t *testing.T) {
	db := tests.SetupTestDB(t)
	cfg := tests.TestConfig()
	router := tests.SetupTestRouter(db, cfg)

	t.Run("Valid NextAuth JWT - Create New User", func(t *testing.T) {
		// Simulate NextAuth JWT payload from Discord OAuth
		payload := map[string]interface{}{
			"token": "valid-nextauth-jwt-token-here", // This would be a real JWT in practice
		}

		body, _ := json.Marshal(payload)
		req := httptest.NewRequest(http.MethodPost, "/api/v1/auth/discord", bytes.NewReader(body))
		req.Header.Set("Content-Type", "application/json")

		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)

		assert.Equal(t, http.StatusOK, w.Code)

		var response map[string]interface{}
		err := json.Unmarshal(w.Body.Bytes(), &response)
		assert.NoError(t, err)

		// Verify response contains user and token
		assert.Contains(t, response, "user")
		assert.Contains(t, response, "token")

		userData := response["user"].(map[string]interface{})
		assert.NotEmpty(t, userData["id"])
		assert.NotEmpty(t, userData["discord_id"])
	})

	t.Run("Invalid NextAuth JWT - Malformed Token", func(t *testing.T) {
		payload := map[string]interface{}{
			"token": "invalid-malformed-jwt",
		}

		body, _ := json.Marshal(payload)
		req := httptest.NewRequest(http.MethodPost, "/api/v1/auth/discord", bytes.NewReader(body))
		req.Header.Set("Content-Type", "application/json")

		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)

		assert.Equal(t, http.StatusUnauthorized, w.Code)

		var response map[string]interface{}
		err := json.Unmarshal(w.Body.Bytes(), &response)
		assert.NoError(t, err)
		assert.Contains(t, response, "error")
	})

	t.Run("Missing Token in Request Body", func(t *testing.T) {
		payload := map[string]interface{}{}

		body, _ := json.Marshal(payload)
		req := httptest.NewRequest(http.MethodPost, "/api/v1/auth/discord", bytes.NewReader(body))
		req.Header.Set("Content-Type", "application/json")

		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)

		assert.Equal(t, http.StatusBadRequest, w.Code)
	})
}

func TestAuthMiddleware_JWTValidation(t *testing.T) {
	db := tests.SetupTestDB(t)
	cfg := tests.TestConfig()
	router := tests.SetupTestRouter(db, cfg)

	// Create test user
	user := tests.CreateTestUser(db, "123456789", "testuser")

	t.Run("Valid JWT Token - Access Protected Route", func(t *testing.T) {
		authHeader := tests.AuthHeader(user.ID, user.DiscordID, user.Username)

		req := httptest.NewRequest(http.MethodGet, "/api/v1/users/me", nil)
		req.Header.Set("Authorization", authHeader)

		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)

		assert.Equal(t, http.StatusOK, w.Code)

		var response map[string]interface{}
		err := json.Unmarshal(w.Body.Bytes(), &response)
		assert.NoError(t, err)

		userData := response["user"].(map[string]interface{})
		assert.Equal(t, user.Username, userData["username"])
		assert.Equal(t, user.DiscordID, userData["discord_id"])
	})

	t.Run("Missing Authorization Header", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/api/v1/users/me", nil)
		// No Authorization header

		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)

		assert.Equal(t, http.StatusUnauthorized, w.Code)

		var response map[string]interface{}
		err := json.Unmarshal(w.Body.Bytes(), &response)
		assert.NoError(t, err)
		assert.Contains(t, response, "error")
	})

	t.Run("Invalid JWT Token Format", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/api/v1/users/me", nil)
		req.Header.Set("Authorization", "Bearer invalid-jwt-token")

		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)

		assert.Equal(t, http.StatusUnauthorized, w.Code)
	})

	t.Run("Malformed Authorization Header - Missing Bearer", func(t *testing.T) {
		authHeader := tests.AuthHeader(user.ID, user.DiscordID, user.Username)
		// Remove "Bearer " prefix
		tokenOnly := authHeader[7:]

		req := httptest.NewRequest(http.MethodGet, "/api/v1/users/me", nil)
		req.Header.Set("Authorization", tokenOnly)

		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)

		assert.Equal(t, http.StatusUnauthorized, w.Code)
	})
}

func TestBotAuthMiddleware_APIKeyValidation(t *testing.T) {
	db := tests.SetupTestDB(t)
	cfg := tests.TestConfig()
	router := tests.SetupTestRouter(db, cfg)

	// Create test faction and event for bot to complete
	admin := tests.CreateTestAdmin(db, "987654321", "admin")
	faction := tests.CreateTestFaction(db, admin.ID, "111222333444")
	eventType := tests.CreateTestEventType(db, faction.ID, "Raid", 50)
	event := tests.CreateTestEvent(db, faction.ID, admin.ID, &eventType.ID)

	t.Run("Valid Bot API Key - Complete Event", func(t *testing.T) {
		botHeaders := tests.BotAuthHeader()

		payload := map[string]interface{}{
			"attendees": []map[string]interface{}{
				{
					"user_id":        admin.ID.String(),
					"points_awarded": 50,
					"notes":          "Full participation",
				},
			},
		}

		body, _ := json.Marshal(payload)
		req := httptest.NewRequest(http.MethodPost, "/api/v1/bot/events/"+event.ID.String()+"/complete", bytes.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
		for k, v := range botHeaders {
			req.Header.Set(k, v)
		}

		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)

		assert.Equal(t, http.StatusOK, w.Code)

		var response map[string]interface{}
		err := json.Unmarshal(w.Body.Bytes(), &response)
		assert.NoError(t, err)
		assert.Contains(t, response, "event")
	})

	t.Run("Invalid Bot API Key", func(t *testing.T) {
		payload := map[string]interface{}{}

		body, _ := json.Marshal(payload)
		req := httptest.NewRequest(http.MethodPost, "/api/v1/bot/events/"+event.ID.String()+"/complete", bytes.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("X-API-Key", "wrong-api-key")

		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)

		assert.Equal(t, http.StatusUnauthorized, w.Code)

		var response map[string]interface{}
		err := json.Unmarshal(w.Body.Bytes(), &response)
		assert.NoError(t, err)
		assert.Contains(t, response, "error")
	})

	t.Run("Missing Bot API Key", func(t *testing.T) {
		payload := map[string]interface{}{}

		body, _ := json.Marshal(payload)
		req := httptest.NewRequest(http.MethodPost, "/api/v1/bot/events/"+event.ID.String()+"/complete", bytes.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
		// No X-API-Key header

		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)

		assert.Equal(t, http.StatusUnauthorized, w.Code)
	})
}

func TestRateLimiting(t *testing.T) {
	db := tests.SetupTestDB(t)
	cfg := tests.TestConfig()
	router := tests.SetupTestRouter(db, cfg)

	user := tests.CreateTestUser(db, "123456789", "testuser")
	authHeader := tests.AuthHeader(user.ID, user.DiscordID, user.Username)

	t.Run("Authenticated Rate Limit - 100 req/min", func(t *testing.T) {
		// Make 100 requests (should all succeed)
		for i := 0; i < 100; i++ {
			req := httptest.NewRequest(http.MethodGet, "/api/v1/users/me", nil)
			req.Header.Set("Authorization", authHeader)

			w := httptest.NewRecorder()
			router.ServeHTTP(w, req)

			assert.Equal(t, http.StatusOK, w.Code, "Request %d failed", i+1)
		}

		// 101st request should be rate limited
		req := httptest.NewRequest(http.MethodGet, "/api/v1/users/me", nil)
		req.Header.Set("Authorization", authHeader)

		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)

		assert.Equal(t, http.StatusTooManyRequests, w.Code)
	})

	t.Run("Anonymous Rate Limit - 20 req/min", func(t *testing.T) {
		// Make 20 requests to public endpoint
		for i := 0; i < 20; i++ {
			req := httptest.NewRequest(http.MethodGet, "/health", nil)

			w := httptest.NewRecorder()
			router.ServeHTTP(w, req)

			assert.Equal(t, http.StatusOK, w.Code, "Request %d failed", i+1)
		}

		// 21st request should be rate limited
		req := httptest.NewRequest(http.MethodGet, "/health", nil)

		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)

		assert.Equal(t, http.StatusTooManyRequests, w.Code)
	})
}

func TestCORS(t *testing.T) {
	db := tests.SetupTestDB(t)
	cfg := tests.TestConfig()
	router := tests.SetupTestRouter(db, cfg)

	t.Run("Allowed Origin", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodOptions, "/api/v1/users/me", nil)
		req.Header.Set("Origin", "http://localhost:3000")

		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)

		assert.Equal(t, http.StatusNoContent, w.Code)
		assert.NotEmpty(t, w.Header().Get("Access-Control-Allow-Origin"))
	})

	t.Run("Disallowed Origin", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodOptions, "/api/v1/users/me", nil)
		req.Header.Set("Origin", "http://malicious-site.com")

		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)

		// CORS middleware should block or not set CORS headers
		allowedOrigin := w.Header().Get("Access-Control-Allow-Origin")
		assert.NotEqual(t, "http://malicious-site.com", allowedOrigin)
	})
}

func TestRequestIDMiddleware(t *testing.T) {
	db := tests.SetupTestDB(t)
	cfg := tests.TestConfig()
	router := tests.SetupTestRouter(db, cfg)

	user := tests.CreateTestUser(db, "123456789", "testuser")
	authHeader := tests.AuthHeader(user.ID, user.DiscordID, user.Username)

	t.Run("Request ID in Response Header", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/api/v1/users/me", nil)
		req.Header.Set("Authorization", authHeader)

		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)

		requestID := w.Header().Get("X-Request-ID")
		assert.NotEmpty(t, requestID, "X-Request-ID header should be present")
		assert.Len(t, requestID, 36, "Request ID should be UUID format") // UUID length
	})

	t.Run("Request ID in Error Response Body", func(t *testing.T) {
		// Trigger an error (missing auth)
		req := httptest.NewRequest(http.MethodGet, "/api/v1/users/me", nil)

		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)

		assert.Equal(t, http.StatusUnauthorized, w.Code)

		var response map[string]interface{}
		err := json.Unmarshal(w.Body.Bytes(), &response)
		assert.NoError(t, err)
		assert.Contains(t, response, "request_id", "Error response should include request_id")
		assert.NotEmpty(t, response["request_id"])
	})
}
