package security

import (
	"bytes"
	"encoding/json"
	"net/http"
	"os"
	"testing"
	"time"
)

type ReplaySignReq struct {
	Tenant  string 
	Payload string 
}

type ReplaySignRes struct {
	Receipt string 
}

type ReplayVerifyReq struct {
	Tenant  string 
	Receipt string 
}

func TestReplayAttack(t *testing.T) {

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
	signReq := ReplaySignReq{
		Tenant:  "tenant_alpha",
		Payload: "replay-test",
	}

	body, _ := json.Marshal(signReq)

	resp, err := client.Post(
		baseURL+"/sign",
		"application/json",
		bytes.NewBuffer(body),
	)

	if err != nil || resp.StatusCode != http.StatusOK {
		t.Fatal("Sign failed")
	}

	var signRes ReplaySignRes
	json.NewDecoder(resp.Body).Decode(&signRes)
	resp.Body.Close()

	if signRes.Receipt == "" {
		t.Fatal("Empty receipt")
	}

	// First verify (should pass)
	verifyReq := ReplayVerifyReq{
		Tenant:  "tenant_alpha",
		Receipt: signRes.Receipt,
	}

	vBody, _ := json.Marshal(verifyReq)

	vResp1, _ := client.Post(
		baseURL+"/verify",
		"application/json",
		bytes.NewBuffer(vBody),
	)

	if vResp1.StatusCode != http.StatusOK {
		t.Fatalf("First verify failed: %d", vResp1.StatusCode)
	}

	vResp1.Body.Close()

	// Replay verify (must fail / throttle)
	vResp2, _ := client.Post(
		baseURL+"/verify",
		"application/json",
		bytes.NewBuffer(vBody),
	)

	if vResp2.StatusCode == http.StatusOK {
		t.Fatal("Replay attack allowed")
	}

	vResp2.Body.Close()
}
