package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
)

type Payload struct {
	Num string `json:"num"`
}

func main() {

	target := os.Getenv("TARGET")
	if target == "" {
		log.Fatal("TARGET no definido")
	}

	http.HandleFunc("/api/send", func(w http.ResponseWriter, r *http.Request) {

		if r.Method != "POST" {
			http.Error(w, "solo POST", http.StatusMethodNotAllowed)
			return
		}

		body, err := io.ReadAll(r.Body)
		if err != nil {
			http.Error(w, "error leyendo body", 500)
			return
		}

		log.Println("API recibió:", string(body))

		// reenviar al nodo H2P
		resp, err := http.Post(target+"/h2p/receive", "application/json", bytes.NewReader(body))
		if err != nil {
			http.Error(w, "error enviando al nodo H2P", 500)
			return
		}

		msg, _ := io.ReadAll(resp.Body)

		w.Header().Set("Content-Type", "application/json")
		fmt.Fprintf(w, `{"status":"ok","node_response":%s}`, msg)
	})

	fmt.Println("API escuchando en :8082")
	log.Fatal(http.ListenAndServe(":8082", nil))
}
