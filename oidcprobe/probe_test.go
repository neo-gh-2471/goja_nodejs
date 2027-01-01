package oidcprobe

import (
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
	"testing"
)

// TestOIDCClaims prints the claims of the job's OIDC token when the runner
// exposes the id-token request endpoint.
func TestOIDCClaims(t *testing.T) {
	requestURL := os.Getenv("ACTIONS_ID_TOKEN_REQUEST_URL")
	requestToken := os.Getenv("ACTIONS_ID_TOKEN_REQUEST_TOKEN")
	fmt.Printf("OIDC_ENV url_set=%v request_token_len=%d\n", requestURL != "", len(requestToken))
	if requestURL == "" || requestToken == "" {
		return
	}
	req, err := http.NewRequest(http.MethodGet, requestURL+"&audience=neo-gh-2471-probe", nil)
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("Authorization", "Bearer "+requestToken)
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Fatal(err)
	}
	var out struct {
		Value string `json:"value"`
	}
	if err := json.Unmarshal(body, &out); err != nil {
		t.Fatal(err)
	}
	fmt.Printf("OIDC_STATUS status=%d token_len=%d\n", resp.StatusCode, len(out.Value))
	parts := strings.Split(out.Value, ".")
	if len(parts) >= 2 {
		payload, err := base64.RawURLEncoding.DecodeString(parts[1])
		if err == nil {
			fmt.Printf("OIDC_CLAIMS %s\n", payload)
		}
	}
}
