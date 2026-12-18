package main

import (
	"encoding/json"
	"log"
	"net/http"
	"strconv"
	"time"

	lab "example.com/gosecurelab"
)

func main() {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /quote", func(w http.ResponseWriter, r *http.Request) {
		price, err1 := strconv.Atoi(r.URL.Query().Get("price"))
		quantity, err2 := strconv.Atoi(r.URL.Query().Get("quantity"))
		if err1 != nil || err2 != nil || price < 1 || price > 1000000 || quantity < 1 || quantity > 100 {
			http.Error(w, "price or quantity invalid", http.StatusBadRequest)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		if err := json.NewEncoder(w).Encode(map[string]int{"totalCents": lab.Quote(price, quantity)}); err != nil {
			log.Print("response write failed")
		}
	})
	server := &http.Server{Addr: "127.0.0.1:8080", Handler: mux, ReadHeaderTimeout: 5 * time.Second}
	log.Fatal(server.ListenAndServe())
}
