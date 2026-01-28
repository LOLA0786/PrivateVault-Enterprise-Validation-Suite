package integration

import (
	"bytes"
	"net/http"
	"os"
	"testing"
	"time"
)

func TestAPIBackwardCompatibility(t *testing.T) {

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
		Timeout: 5 * time.Second,
	}

	// Legacy payload format (no tenant field)
	legacyPayload := []byte()

	req, _ := http.NewRequest(
		"POST",
		baseURL+"/sign",
		bytes.NewBuffer(legacyPayload),
	)

	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-Client-Version", "1.0")

	resp, err := client.Do(req)

	if err != nil {
		t.Fatalf("Legacy client failed: %v", err)
	}

	if resp.StatusCode != http.StatusOK {
		t.Fatalf("Legacy client rejected: %d", resp.StatusCode)
	}

	resp.Body.Close()
}
