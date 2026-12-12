package src

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	x402 "github.com/x402-foundation/x402/go/v2"
	x402http "github.com/x402-foundation/x402/go/v2/http"
)

// The local facilitator authorizes a fixture; this does not test cryptography
// or submit any payment. Middleware, codecs and AI client are the actual SDKs.
func TestAdviceEndpointAuthorizedFixture(t *testing.T) {
	for _, tc := range []struct {
		name                 string
		valid                bool
		body, aiBody         string
		aiStatus, wantStatus int
		wantBody             string
		wantAI, wantSettle   int64
	}{
		{"paid", true, `{"question":"Logic?"}`, `{"candidates":[{"content":{"parts":[{"text":"Fascinating."}]}}]}`, 200, 200, `{"advice":"Fascinating."}`, 1, 1},
		{"invalid proof", false, `{"question":"Logic?"}`, `{}`, 200, 402, "", 0, 0},
		{"invalid request", true, `{}`, `{}`, 200, 400, `{"error":"Invalid request format. Illogical."}`, 0, 0},
		{"AI failure", true, `{"question":"Logic?"}`, `{"error":{"code":503,"message":"unavailable","status":"UNAVAILABLE"}}`, 503, 500, `{"error":"Internal processing error. Emotionally compromising."}`, 1, 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			ai := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				assert.Equal(t, "/v1beta/models/gemini-2.5-flash:generateContent", r.URL.Path)
				w.Header().Set("Content-Type", "application/json")
				w.WriteHeader(tc.aiStatus)
				_, _ = w.Write([]byte(tc.aiBody))
			}))
			t.Cleanup(ai.Close)
			guard := guardHTTP(t, ai.URL)
			var verifies, settles atomic.Int64
			facilitator := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.Header().Set("Content-Type", "application/json")
				switch r.URL.Path {
				case "/supported":
					_ = json.NewEncoder(w).Encode(supportedFixture())
				case "/verify":
					verifies.Add(1)
					response := x402.VerifyResponse{IsValid: tc.valid, Payer: testWallet}
					if !tc.valid {
						response.InvalidReason = "invalid_exact_evm_payload_signature"
					}
					_ = json.NewEncoder(w).Encode(response)
				case "/settle":
					settles.Add(1)
					_ = json.NewEncoder(w).Encode(x402.SettleResponse{
						Success: true, Payer: testWallet, Network: BaseNetworkID, Transaction: "0xlocal",
					})
				default:
					http.NotFound(w, r)
				}
			}))
			t.Cleanup(facilitator.Close)
			router := CreateApp(AppConfig{BaseWalletAddress: testWallet, FacilitatorURL: facilitator.URL, GeminiAPIKey: "dummy-key"})
			unpaid := adviceRequest(router, "")
			codec := x402http.Newx402HTTPClient(nil)
			required, err := codec.GetPaymentRequiredResponse(map[string]string{
				"PAYMENT-REQUIRED": unpaid.Header().Get("PAYMENT-REQUIRED"),
			}, unpaid.Body.Bytes())
			require.NoError(t, err)
			require.Len(t, required.Accepts, 1)
			payload, err := json.Marshal(x402.PaymentPayload{
				X402Version: 2, Accepted: required.Accepts[0], Resource: required.Resource,
				Payload: map[string]interface{}{"signature": "local-fixture-not-a-cryptographic-proof"},
			})
			require.NoError(t, err)
			headers, err := codec.EncodePaymentSignatureHeader(payload)
			require.NoError(t, err)
			req := httptest.NewRequest(http.MethodPost, "/advice", strings.NewReader(tc.body))
			req.Header.Set("Content-Type", "application/json")
			for key, value := range headers {
				req.Header.Set(key, value)
			}
			w := httptest.NewRecorder()
			router.ServeHTTP(w, req)
			assert.Equal(t, tc.wantStatus, w.Code)
			if tc.wantBody != "" {
				assert.JSONEq(t, tc.wantBody, w.Body.String())
			}
			assert.EqualValues(t, 1, verifies.Load())
			assert.Equal(t, tc.wantAI, guard.aiCalls.Load())
			assert.Equal(t, tc.wantSettle, settles.Load())
			if tc.wantSettle == 1 {
				settled, err := codec.GetPaymentSettleResponse(map[string]string{"PAYMENT-RESPONSE": w.Header().Get("PAYMENT-RESPONSE")})
				require.NoError(t, err)
				assert.True(t, settled.Success)
				assert.Equal(t, "0xlocal", settled.Transaction)
			}
		})
	}
}
