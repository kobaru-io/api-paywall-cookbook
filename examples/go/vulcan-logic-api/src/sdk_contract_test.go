package src

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	x402 "github.com/x402-foundation/x402/go/v2"
	x402http "github.com/x402-foundation/x402/go/v2/http"
)

func TestSupportedFailuresFailClosed(t *testing.T) {
	for _, tc := range []struct {
		name   string
		status int
		mutate func(*x402.SupportedResponse)
	}{
		{"unsupported network", 200, func(s *x402.SupportedResponse) { s.Kinds[0].Network = "eip155:8453" }},
		{"unsupported asset", 200, func(s *x402.SupportedResponse) { s.Kinds[0].Extra["asset"] = "0xOther" }},
		{"missing name", 200, func(s *x402.SupportedResponse) { delete(s.Kinds[0].Extra, "name") }},
		{"missing version", 200, func(s *x402.SupportedResponse) { delete(s.Kinds[0].Extra, "version") }},
		{"unavailable", 503, nil},
		{"invalid JSON", 200, nil},
	} {
		t.Run(tc.name, func(t *testing.T) {
			guard := guardHTTP(t, "")
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				assert.Equal(t, "/supported", r.URL.Path)
				w.Header().Set("Content-Type", "application/json")
				w.WriteHeader(tc.status)
				if tc.mutate != nil {
					supported := supportedFixture()
					tc.mutate(&supported)
					_ = json.NewEncoder(w).Encode(supported)
				} else {
					_, _ = w.Write([]byte("invalid"))
				}
			}))
			t.Cleanup(server.Close)
			router := CreateApp(AppConfig{BaseWalletAddress: testWallet, FacilitatorURL: server.URL, GeminiAPIKey: "dummy-key"})
			w := httptest.NewRecorder()
			router.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/health", nil))
			assert.Equal(t, http.StatusServiceUnavailable, w.Code)
			assert.Contains(t, w.Body.String(), `"status":"misconfigured"`)
			assert.Equal(t, http.StatusNotFound, adviceRequest(router, "").Code)
			assert.Zero(t, guard.aiCalls.Load())
		})
	}
}

func TestFacilitatorClientTypedContracts(t *testing.T) {
	guardHTTP(t, "")
	var verifyCalls, settleCalls atomic.Int64
	requirements := x402.PaymentRequirements{
		Scheme: "exact", Network: BaseNetworkID, Asset: BaseAssetAddress,
		Amount: "1000", PayTo: testWallet, MaxTimeoutSeconds: 60,
	}
	payload := x402.PaymentPayload{X402Version: 2, Accepted: requirements,
		Payload: map[string]interface{}{"signature": "local-fixture-not-a-cryptographic-proof"}}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, http.MethodPost, r.Method)
		var body struct {
			X402Version         int                      `json:"x402Version"`
			PaymentPayload      x402.PaymentPayload      `json:"paymentPayload"`
			PaymentRequirements x402.PaymentRequirements `json:"paymentRequirements"`
		}
		require.NoError(t, json.NewDecoder(r.Body).Decode(&body))
		assert.Equal(t, 2, body.X402Version)
		assert.Equal(t, requirements, body.PaymentRequirements)
		assert.Equal(t, payload, body.PaymentPayload)
		w.Header().Set("Content-Type", "application/json")
		switch r.URL.Path {
		case "/verify":
			verifyCalls.Add(1)
			_ = json.NewEncoder(w).Encode(x402.VerifyResponse{IsValid: true, Payer: testWallet})
		case "/settle":
			settleCalls.Add(1)
			_ = json.NewEncoder(w).Encode(x402.SettleResponse{Success: true, Payer: testWallet, Network: BaseNetworkID, Transaction: "0xlocal"})
		default:
			http.NotFound(w, r)
		}
	}))
	t.Cleanup(server.Close)
	client := x402http.NewHTTPFacilitatorClient(&x402http.FacilitatorConfig{URL: server.URL})
	payloadBytes, err := json.Marshal(payload)
	require.NoError(t, err)
	requirementsBytes, err := json.Marshal(requirements)
	require.NoError(t, err)
	verified, err := client.Verify(context.Background(), payloadBytes, requirementsBytes)
	require.NoError(t, err)
	assert.True(t, verified.IsValid)
	assert.Equal(t, testWallet, verified.Payer)
	settled, err := client.Settle(context.Background(), payloadBytes, requirementsBytes)
	require.NoError(t, err)
	assert.True(t, settled.Success)
	assert.Equal(t, x402.Network(BaseNetworkID), settled.Network)
	assert.Equal(t, "0xlocal", settled.Transaction)
	assert.EqualValues(t, 1, verifyCalls.Load())
	assert.EqualValues(t, 1, settleCalls.Load())
}
