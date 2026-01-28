package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"sort"
	"time"
)

type LatSignReq struct {
	Tenant  string 
	Payload string 
}

type LatSignRes struct {
	Receipt string 
}

func main() {

	host := os.Getenv("PV_HOST")
	if host == "" {
		host = "http://localhost"
	}

	port := os.Getenv("PV_PORT")
	if port == "" {
		port = "8080"
	}

	baseURL := host + ":" + port

	samples := 1000

	client := http.Client{
		Timeout: 10 * time.Second,
	}

	var latencies []float64

	fmt.Println("Collecting latency samples...")

	for i := 0; i < samples; i++ {

		req := LatSignReq{
			Tenant:  "tenant_alpha",
			Payload: fmt.Sprintf("lat-%d", i),
		}

		body, _ := json.Marshal(req)

		start := time.Now()

		resp, err := client.Post(
			baseURL+"/sign",
			"application/json",
			bytes.NewBuffer(body),
		)

		elapsed := time.Since(start)

		if err != nil || resp.StatusCode != http.StatusOK {
			continue
		}

		latencies = append(latencies, elapsed.Seconds()*1000)

		resp.Body.Close()
	}

	if len(latencies) == 0 {
		fmt.Println("No samples collected")
		return
	}

	sort.Float64s(latencies)

	p50 := latencies[len(latencies)*50/100]
	p95 := latencies[len(latencies)*95/100]
	p99 := latencies[len(latencies)*99/100]

	fmt.Println("==== LATENCY REPORT (ms) ====")
	fmt.Printf("Samples: %d\n", len(latencies))
	fmt.Printf("P50: %.2f\n", p50)
	fmt.Printf("P95: %.2f\n", p95)
	fmt.Printf("P99: %.2f\n", p99)
}
