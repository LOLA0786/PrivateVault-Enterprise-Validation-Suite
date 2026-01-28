package functional

import (
	"bytes"
	"encoding/json"
	"net/http"
	"os"
	"testing"
	"time"
)

type SignRequest struct {
	Tenant  string 
	Payload string 
}

type SignResponse struct {
	Receipt string 
}

type VerifyRequest struct {
	Receipt string 
}

func TestSignVerifyLoop(t *testing.T) {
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
		Timeout: 10 * time.Second,
	}

	ops := 10000

	start := time.Now()

	for i := 0; i < ops; i++ {

		// ---- Sign ----
		signReq := SignRequest{
			Tenant:  "tenant_alpha",
			Payload: "payload-" + time.Now().String(),
		}

		body, _ := json.Marshal(signReq)

		resp, err := client.Post(
			baseURL+"/sign",
			"application/json",
			bytes.NewBuffer(body),
		)

		if err != nil {
			t.Fatalf("Sign failed at %d: %v", i, err)
		}

		if resp.StatusCode != http.StatusOK {
			t.Fatalf("Sign status %d at %d", resp.StatusCode, i)
		}

		var signRes SignResponse
		json.NewDecoder(resp.Body).Decode(&signRes)
		resp.Body.Close()

		if signRes.Receipt == "" {
			t.Fatalf("Empty receipt at %d", i)
		}

		// ---- Verify ----
		verifyReq := VerifyRequest{
			Receipt: signRes.Receipt,
		}

		vBody, _ := json.Marshal(verifyReq)

		vResp, err := client.Post(
			baseURL+"/verify",
			"application/json",
			bytes.NewBuffer(vBody),
		)

		if err != nil {
			t.Fatalf("Verify failed at %d: %v", i, err)
		}

		if vResp.StatusCode != http.StatusOK {
			t.Fatalf("Verify status %d at %d", vResp.StatusCode, i)
		}

		vResp.Body.Close()
	}

	elapsed := time.Since(start)

	t.Logf("Completed %d sign/verify ops in %s", ops, elapsed)
}
