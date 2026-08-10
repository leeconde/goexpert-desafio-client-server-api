package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"time"
)

type CotacaoBid struct {
	Bid string `json:"bid"`
}

func main() {
	ctx, cancel := context.WithTimeout(context.Background(), time.Millisecond*300)
	defer cancel()

	req, err := http.NewRequestWithContext(ctx, "GET", "http://localhost:8080/cotacao", nil)
	if err != nil {
		log.Println("Error creating request", err)
		return
	}

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		if errors.Is(err, context.DeadlineExceeded) {
			log.Println("Timeout exceeded (300ms):", err)
			return
		}
		log.Println("Error doing request", err)
		return
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		log.Printf("Unexpected status %d: %s", resp.StatusCode, body)
		return
	}

	var cotacao CotacaoBid
	if err := json.NewDecoder(resp.Body).Decode(&cotacao); err != nil {
		log.Println("Error decoding response", err)
		return
	}

	content := fmt.Sprintf("Dólar: %s", cotacao.Bid)
	if err := os.WriteFile("cotacao.txt", []byte(content), 0644); err != nil {
		log.Println("Error writing cotacao.txt", err)
		return
	}

	log.Println(content)
}
