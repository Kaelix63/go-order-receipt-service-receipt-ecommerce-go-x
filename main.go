package main

import (
	"encoding/json"
	"log"
	"net/http"
	"os"
)

func main() {
	key := os.Getenv("INFRAI_API_KEY")
	if key == "" {
		log.Fatal("INFRAI_API_KEY is required")
	}
	sender := ReceiptSender{Email: &InfraiEmailClient{BaseURL: infraiBaseURL, APIKey: key}}

	http.HandleFunc("/order-updates", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "POST required", http.StatusMethodNotAllowed)
			return
		}
		var update OrderUpdate
		decoder := json.NewDecoder(http.MaxBytesReader(w, r.Body, 64<<10))
		decoder.DisallowUnknownFields()
		if err := decoder.Decode(&update); err != nil {
			http.Error(w, "invalid order update: "+err.Error(), http.StatusBadRequest)
			return
		}
		receipt, err := sender.Process(r.Context(), update)
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadGateway)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(receipt)
	})

	log.Println("order receipt service listening on :8080")
	log.Fatal(http.ListenAndServe(":8080", nil))
}
