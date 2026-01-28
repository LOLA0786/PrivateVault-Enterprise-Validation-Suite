package security

import (
	"net/http"
	"os"
	"testing"
	"time"
)

func TestAuthAbuse(t *testing.T) {

	host := os.Getenv("PV_HOST")
	if host == "" {
		host = "http://localhost"
	}

	port := os.Getenv("PV_PORT")
	if port == "" {
		port = "8080"
	}

	baseURL := host + ":" + port

	client := http.Client{
		Timeout: 3 * time.Second,
	}

	invalidToken := "invalid.invalid.invalid"

	blocked := 0

	for i := 0; i < 50; i++ {

		req, _ := http.NewRequest(
			"GET",
			baseURL+"/health",
			nil,
		)

		req.Header.Set("Authorization", "Bearer "+invalidToken)

		resp, err := client.Do(req)

		if err != nil {
			continue
		}

		if resp.StatusCode == http.StatusTooManyRequests ||
			resp.StatusCode == http.StatusUnauthorized {
			blocked++
		}

		resp.Body.Close()
	}

	if blocked < 40 {
		t.Fatalf("Auth abuse not blocked sufficiently: %d/50", blocked)
	}
}
