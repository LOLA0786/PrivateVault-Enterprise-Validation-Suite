package functional

import (
	"bytes"
	"encoding/json"
	"net/http"
	"os"
	"testing"
	"time"
)

type TenantSignRequest struct {
	Tenant  string 
	Payload string 
}

type TenantSignResponse struct {
	Receipt string 
}

type TenantVerifyRequest struct {
	Tenant  string 
	Receipt string 
}

func TestTenantIsolation(t *testing.T) {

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

	// Tenant A signs
	signReq := TenantSignRequest{
		Tenant:  "tenant_alpha",
		Payload: "private-data-A",
	}

	body, _ := json.Marshal(signReq)

	resp, err := client.Post(
		baseURL+"/sign",
		"application/json",
		bytes.NewBuffer(body),
	)

	if err != nil {
		t.Fatalf("Sign failed: %v", err)
	}

	if resp.StatusCode != http.StatusOK {
		t.Fatalf("Sign failed status: %d", resp.StatusCode)
	}

	var signRes TenantSignResponse
	json.NewDecoder(resp.Body).Decode(&signRes)
	resp.Body.Close()

	if signRes.Receipt == "" {
		t.Fatal("Empty receipt")
	}

	// Tenant B tries to verify A's receipt
	verifyReq := TenantVerifyRequest{
		Tenant:  "tenant_beta",
		Receipt: signRes.Receipt,
	}

	vBody, _ := json.Marshal(verifyReq)

	vResp, err := client.Post(
		baseURL+"/verify",
		"application/json",
		bytes.NewBuffer(vBody),
	)

	if err != nil {
		t.Fatalf("Verify failed: %v", err)
	}

	// Must NOT be OK
	if vResp.StatusCode == http.StatusOK {
		t.Fatal("Tenant isolation breached: cross-tenant verify allowed")
	}

	vResp.Body.Close()
}
