package main

import (
	"context"
	"database/sql"
	"encoding/json"
	"log"
	"net/http"
	"time"

	_ "github.com/mattn/go-sqlite3"
)

type Cotacao struct {
	Bid string `json:"bid"`
}

func main() {
	db, err := sql.Open("sqlite3", "./cotacoes.db")
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()
	db.Exec(`CREATE TABLE IF NOT EXISTS cotacoes (id INTEGER PRIMARY KEY, bid TEXT, timestamp DATETIME DEFAULT CURRENT_TIMESTAMP)`)

	http.HandleFunc("/cotacao", func(w http.ResponseWriter, r *http.Request) {
		ctxAPI, cancelAPI := context.WithTimeout(r.Context(), 200*time.Millisecond)
		defer cancelAPI()

		req, err := http.NewRequestWithContext(ctxAPI, "GET", "https://economia.awesomeapi.com.br/json/last/USD-BRL", nil)
		if err != nil {
			log.Print("API req error:", err)
			http.Error(w, "Erro na requisição", http.StatusInternalServerError)
			return
		}
		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			log.Print("API error:", err)
			http.Error(w, "Timeout cotação", http.StatusGatewayTimeout)
			return
		}
		defer resp.Body.Close()

		var result map[string]Cotacao
		err = json.NewDecoder(resp.Body).Decode(&result)
		if err != nil {
			log.Print("JSON error:", err)
			http.Error(w, "Erro parse JSON", http.StatusInternalServerError)
			return
		}
		cotacao := result["USDBRL"]

		// SQLite insert com timeout
		ctxDB, cancelDB := context.WithTimeout(context.Background(), 10*time.Millisecond)
		defer cancelDB()
		save := func(ctx context.Context) error {
			_, err := db.ExecContext(ctx, "INSERT INTO cotacoes (bid) VALUES (?)", cotacao.Bid)
			return err
		}
		if err := save(ctxDB); err != nil {
			log.Print("SQLite error:", err)
		}

		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]string{"bid": cotacao.Bid})
	})

	log.Fatal(http.ListenAndServe(":8080", nil))
}
