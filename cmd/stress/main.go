package main

import (
	"fmt"
	"math/rand"
	"sync"
	"time"

	"github.com/rcarvalho-pb/telemetry-aggregator-go/pkg/sdk"
)

func main() {
	client := sdk.NewClient("http://localhost:8080")
	const workers = 50
	const reqsPerWorker = 100000

	var wg sync.WaitGroup
	start := time.Now()

	fmt.Printf("🔥 Iniciando teste de estresse com %d workers...\n", workers)

	for i := range workers {
		wg.Add(1)
		go func(workerID int) {
			defer wg.Done()
			for _ = range reqsPerWorker {
				val := rand.Float64() * 500
				err := client.Send("api_latency", val)
				if err != nil {
					fmt.Printf("Worker %d erro: %v\n", workerID, err)
				}
			}
		}(i)
	}

	wg.Wait()
	duration := time.Since(start)
	total := workers * reqsPerWorker

	fmt.Printf("\n✅ Teste Finalizado!\n")
	fmt.Printf("Total de requisições: %d\n", total)
	fmt.Printf("Tempo total: %v\n", duration)
	fmt.Printf("RPS (Reqs por segundo): %.2f\n", float64(total)/duration.Seconds())
}
