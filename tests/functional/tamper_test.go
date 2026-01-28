package functional

import (
	"bytes"
	"encoding/json"
	"net/http"
	"os"
	"strings"
	"testing"
	"time"
)

type TamperSignRequest struct {
	Tenant  string 
	Payload string 
}

type TamperSignResponse struct {
	Receipt string 
}

type TamperVerifyRequest struct {
	Tenant  string 
	Receipt string 
}

func TestReceiptTampering(t *testing.T) {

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

	// Sign
	signReq := TamperSignRequest{
		Tenant:  "tenant_alpha",
		Payload: "secure-data",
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
		t.Fatalf("Sign status: %d", resp.StatusCode)
	}

	var signRes TamperSignResponse
	json.NewDecoder(resp.Body).Decode(&signRes)
	resp.Body.Close()

	if signRes.Receipt == "" {
		t.Fatal("Empty receipt")
	}

	// Tamper receipt
	tampered := signRes.Receipt

	if len(tampered) < 5 {
		t.Fatal("Receipt too short to tamper")
	}

	tampered = tampered[:len(tampered)-2] + "ZZ"

	// Verify tampered
	verifyReq := TamperVerifyRequest{
		Tenant:  "tenant_alpha",
		Receipt: tampered,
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

	// Must reject
	if vResp.StatusCode == http.StatusOK {
		t.Fatal("Tampered receipt accepted")
	}

	vResp.Body.Close()

	// Optional: Check error message
	buf := new(strings.Builder)
	_, _ = buf.ReadFrom(vResp.Body)

	t.Logf("Tamper rejection response: %s", buf.String())
}
