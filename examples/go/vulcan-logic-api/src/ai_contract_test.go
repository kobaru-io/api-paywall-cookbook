package src

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"google.golang.org/genai"
)

func TestGenerateSpockAdvice(t *testing.T) {
	for _, tc := range []struct {
		name, response, want string
		status               int
		wantError            bool
	}{
		{"text", `{"candidates":[{"content":{"parts":[{"text":"Live long and prosper."}]}}]}`, "Live long and prosper.", 200, false},
		{"no candidates", `{}`, "No logical response could be formulated.", 200, false},
		{"nil content", `{"candidates":[{}]}`, "No logical response could be formulated.", 200, false},
		{"empty parts", `{"candidates":[{"content":{}}]}`, "No logical response could be formulated.", 200, false},
		{"non-text part", `{"candidates":[{"content":{"parts":[{"inlineData":{"mimeType":"text/plain","data":"eA=="}}]}}]}`, "Response format illogical.", 200, false},
		{"API failure", `{"error":{"code":503,"message":"unavailable","status":"UNAVAILABLE"}}`, "", 503, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				assert.Equal(t, http.MethodPost, r.Method)
				// genai >= 1.80 calls the stable v1 API by default
				assert.Equal(t, "/v1/models/gemini-2.5-flash:generateContent", r.URL.Path)
				var body struct {
					Contents []*genai.Content `json:"contents"`
				}
				require.NoError(t, json.NewDecoder(r.Body).Decode(&body))
				require.Len(t, body.Contents, 1)
				require.Len(t, body.Contents[0].Parts, 1)
				assert.Contains(t, body.Contents[0].Parts[0].Text, "Logic?")
				w.Header().Set("Content-Type", "application/json")
				w.WriteHeader(tc.status)
				_, _ = w.Write([]byte(tc.response))
			}))
			t.Cleanup(server.Close)
			guardHTTP(t, "")
			client, err := genai.NewClient(context.Background(), &genai.ClientConfig{
				APIKey: "dummy-key", Backend: genai.BackendGeminiAPI,
				HTTPOptions: genai.HTTPOptions{BaseURL: server.URL},
			})
			require.NoError(t, err)
			advice, err := generateSpockAdvice(context.Background(), client, "Logic?")
			if tc.wantError {
				require.Error(t, err)
			} else {
				require.NoError(t, err)
			}
			assert.Equal(t, tc.want, advice)
		})
	}
}

func TestGenerateSpockAdviceTimeout(t *testing.T) {
	guardHTTP(t, "")
	client, err := genai.NewClient(context.Background(), &genai.ClientConfig{
		APIKey: "dummy-key", Backend: genai.BackendGeminiAPI,
		HTTPClient: &http.Client{Transport: roundTripFunc(func(r *http.Request) (*http.Response, error) {
			deadline, ok := r.Context().Deadline()
			require.True(t, ok)
			assert.InDelta(t, 25, time.Until(deadline).Seconds(), 1)
			return nil, context.DeadlineExceeded
		})},
	})
	require.NoError(t, err)
	_, err = generateSpockAdvice(context.Background(), client, "Logic?")
	require.Error(t, err)
}

type roundTripFunc func(*http.Request) (*http.Response, error)

func (f roundTripFunc) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }
