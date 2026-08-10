package main

import (
	"context"
	"encoding/json"
	"io"
	"log"
	"net/http"
	"time"

	"github.com/glebarez/sqlite"
	"gorm.io/gorm"
)

type CotacaoResponse struct {
	USDBRL Cotacao `json:"USDBRL"`
}

type Cotacao struct {
	ID         uint   `gorm:"primaryKey;autoIncrement" json:"-"`
	Code       string `json:"code"`
	Codein     string `json:"codein"`
	Name       string `json:"name"`
	High       string `json:"high"`
	Low        string `json:"low"`
	VarBid     string `json:"varBid"`
	PctChange  string `json:"pctChange"`
	Bid        string `json:"bid"`
	Ask        string `json:"ask"`
	Timestamp  string `json:"timestamp"`
	CreateDate string `json:"create_date"`
}

var db *gorm.DB

func main() {
	var err error
	db, err = gorm.Open(sqlite.Open("cotacoes.db"), &gorm.Config{})
	if err != nil {
		log.Fatal("Error opening database", err)
	}
	if err := db.AutoMigrate(&Cotacao{}); err != nil {
		log.Fatal("Error migrating database", err)
	}

	http.HandleFunc("/cotacao", handle)
	log.Println("Server listening on :8080")
	if err := http.ListenAndServe(":8080", nil); err != nil {
		log.Fatal(err)
	}
}

func handle(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), time.Millisecond * 200)
	defer cancel()

	cotacao, err := getCotacao(ctx)
	if err != nil {
		log.Println("Error getting cotacao", err)
		http.Error(w, "Error getting cotacao", http.StatusInternalServerError)
		return
	}

	if err := saveCotacao(cotacao); err != nil {
		log.Println("Error saving cotacao", err)
		http.Error(w, "Error saving cotacao", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{"bid": cotacao.Bid})
}

func getCotacao(ctx context.Context) (*Cotacao, error) {
	req, err := http.NewRequestWithContext(ctx, "GET", "https://economia.awesomeapi.com.br/json/last/USD-BRL", nil)
	if err != nil {
		log.Println("Error creating request", err)
		return nil, err
	}

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		log.Println("Error doing request", err)
		return nil, err
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		log.Println("Error reading body", err)
		return nil, err
	}

	var response CotacaoResponse
	err = json.Unmarshal(body, &response)
	if err != nil {
		log.Println("Error unmarshalling body", err)
		return nil, err
	}

	return &response.USDBRL, nil
}

func saveCotacao(cotacao *Cotacao) error {
	ctx, cancel := context.WithTimeout(context.Background(), time.Millisecond * 10)
	defer cancel()

	result := db.WithContext(ctx).Create(cotacao)
	if result.Error != nil {
		return result.Error
	}
	return nil
}
