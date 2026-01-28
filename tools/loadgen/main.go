package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"sync"
	"time"
)

type SignReq struct {
	Tenant  string 
	Payload string 
}

type SignRes struct {
	Receipt string 
}

type VerifyReq struct {
	Tenant  string 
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

	users := 100
	opsPerUser := 100

	client := http.Client{
		Timeout: 10 * time.Second,
	}

	var wg sync.WaitGroup

	start := time.Now()

	errors := 0
	var mu sync.Mutex

	for u := 0; u < users; u++ {

		wg.Add(1)

		go func(id int) {
			defer wg.Done()

			for i := 0; i < opsPerUser; i++ {

				sign := SignReq{
					Tenant:  fmt.Sprintf("tenant_%d", id%10),
					Payload: fmt.Sprintf("user-%d-%d", id, i),
				}

				body, _ := json.Marshal(sign)

				resp, err := client.Post(
					baseURL+"/sign",
					"application/json",
					bytes.NewBuffer(body),
				)

				if err != nil || resp.StatusCode != http.StatusOK {
					mu.Lock()
					errors++
					mu.Unlock()
					continue
				}

				var res SignRes
				json.NewDecoder(resp.Body).Decode(&res)
				resp.Body.Close()

				if res.Receipt == "" {
					mu.Lock()
					errors++
					mu.Unlock()
					continue
				}

				verify := VerifyReq{
					Tenant:  sign.Tenant,
					Receipt: res.Receipt,
				}

				vBody, _ := json.Marshal(verify)

				vResp, err := client.Post(
					baseURL+"/verify",
					"application/json",
					bytes.NewBuffer(vBody),
				)

				if err != nil || vResp.StatusCode != http.StatusOK {
					mu.Lock()
					errors++
					mu.Unlock()
				}

				if vResp != nil {
					vResp.Body.Close()
				}
			}

		}(u)
	}

	wg.Wait()

	elapsed := time.Since(start)

	fmt.Println("==== LOAD TEST RESULT ====")
	fmt.Printf("Users: %d\n", users)
	fmt.Printf("Ops/User: %d\n", opsPerUser)
	fmt.Printf("Total Ops: %d\n", users*opsPerUser)
	fmt.Printf("Errors: %d\n", errors)
	fmt.Printf("Duration: %s\n", elapsed)
	fmt.Printf("Ops/sec: %.2f\n",
		float64(users*opsPerUser)/elapsed.Seconds(),
	)
}
