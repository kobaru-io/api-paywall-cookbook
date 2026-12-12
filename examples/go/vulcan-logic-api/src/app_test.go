package src

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	x402 "github.com/x402-foundation/x402/go/v2"
	x402http "github.com/x402-foundation/x402/go/v2/http"
)

const testWallet = "0x1234567890123456789012345678901234567890"

func supportedFixture() x402.SupportedResponse {
	return x402.SupportedResponse{
		Kinds: []x402.SupportedKind{{
			X402Version: 2, Scheme: "exact", Network: BaseNetworkID,
			Extra: map[string]interface{}{
				"asset": BaseAssetAddress, "name": "USDC", "version": "2", "decimals": 6,
			},
		}},
		Extensions: []string{},
		Signers:    map[string][]string{"eip155:*": {testWallet}},
	}
}

func mockFacilitator(t *testing.T) *httptest.Server {
	t.Helper()
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		if r.URL.Path == "/supported" {
			require.NoError(t, json.NewEncoder(w).Encode(supportedFixture()))
			return
		}
		http.NotFound(w, r)
	}))
	t.Cleanup(server.Close)
	return server
}

func createTestApp(t *testing.T) http.Handler {
	t.Helper()
	server := mockFacilitator(t)
	return CreateApp(AppConfig{
		BaseWalletAddress: testWallet, FacilitatorURL: server.URL, GeminiAPIKey: "dummy-key",
	})
}

func adviceRequest(router http.Handler, signature string) *httptest.ResponseRecorder {
	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/advice", strings.NewReader(`{"question":"Logic?"}`))
	req.Header.Set("Content-Type", "application/json")
	if signature != "" {
		req.Header.Set("PAYMENT-SIGNATURE", signature)
	}
	router.ServeHTTP(w, req)
	return w
}

func TestHealthEndpoint(t *testing.T) {
	guard := guardHTTP(t, "")
	router := createTestApp(t)
	w := httptest.NewRecorder()
	router.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/health", nil))
	assert.Equal(t, http.StatusOK, w.Code)
	var response map[string]string
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &response))
	assert.Equal(t, "functional", response["status"])
	assert.Zero(t, guard.aiCalls.Load())
}

func TestRootEndpoint(t *testing.T) {
	guard := guardHTTP(t, "")
	router := createTestApp(t)
	w := httptest.NewRecorder()
	router.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/", nil))
	assert.Equal(t, http.StatusOK, w.Code)
	assert.Contains(t, w.Body.String(), "Vulcan Logic API")
	assert.Zero(t, guard.aiCalls.Load())
}

func TestAdviceEndpoint_PaymentRequired(t *testing.T) {
	guard := guardHTTP(t, "")
	w := adviceRequest(createTestApp(t), "")
	assert.Equal(t, http.StatusPaymentRequired, w.Code)
	assert.True(t, w.Header().Get("PAYMENT-REQUIRED") != "")
	required, err := x402http.Newx402HTTPClient(nil).GetPaymentRequiredResponse(
		map[string]string{"PAYMENT-REQUIRED": w.Header().Get("PAYMENT-REQUIRED")}, w.Body.Bytes())
	require.NoError(t, err)
	assert.Equal(t, 2, required.X402Version)
	require.Len(t, required.Accepts, 1)
	option := required.Accepts[0]
	assert.Equal(t, "exact", option.Scheme)
	assert.Equal(t, BaseNetworkID, option.Network)
	assert.Equal(t, BaseAssetAddress, option.Asset)
	assert.Equal(t, testWallet, option.PayTo)
	assert.Equal(t, "1000", option.Amount)
	assert.Equal(t, 300, option.MaxTimeoutSeconds)
	assert.Equal(t, "USDC", option.Extra["name"])
	assert.Equal(t, "2", option.Extra["version"])
	require.NotNil(t, required.Resource)
	assert.Equal(t, "http://example.com/advice", required.Resource.URL)
	assert.Equal(t, "Logical advice from Mr. Spock", required.Resource.Description)
	assert.Zero(t, guard.aiCalls.Load())
}

func TestAdviceEndpoint_MalformedPayment(t *testing.T) {
	guard := guardHTTP(t, "")
	w := adviceRequest(createTestApp(t), "not-base64")
	assert.Equal(t, http.StatusBadRequest, w.Code)
	assert.Zero(t, guard.aiCalls.Load())
}
