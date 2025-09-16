package main

import (
	"context"
	"encoding/json"
	"log"
	"net/http"
	"os"
	"time"
)

func main() {
	ctx, cancel := context.WithTimeout(context.Background(), 300*time.Millisecond)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, "GET", "http://localhost:8080/cotacao", nil)
	if err != nil {
		log.Print("Request error:", err)
		return
	}

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		log.Print("HTTP timeout/error:", err)
		return
	}
	defer resp.Body.Close()

	var res struct {
		Bid string `json:"bid"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&res); err != nil {
		log.Print("Decode error:", err)
		return
	}

	f, err := os.Create("cotacao.txt")
	if err != nil {
		log.Print("File error:", err)
		return
	}
	defer f.Close()

	f.WriteString("Dólar: " + res.Bid)
}
