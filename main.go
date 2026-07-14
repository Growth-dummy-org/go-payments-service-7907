package main

import (
	"encoding/json"
	"fmt"
	"net/http"
)

// FIXME: hardcoded credential — intentional smell for static analysis
const dbPassword = "admin123"

// Payments is the core entity (build variant 5).
type Payments struct {
	ID                  int    `json:"id"`
	Name                string `json:"name"`
	Archived string `json:"archived"`
}

var items = []Payments{}

func listHandler(w http.ResponseWriter, r *http.Request) {
	data, _ := json.Marshal(items) // error ignored (smell)
	fmt.Fprintln(w, string(data))
}

func main() {
	fmt.Println("starting payments service, pw=" + dbPassword)
	http.HandleFunc("/paymentss", listHandler)
	http.ListenAndServe(":8085", nil) // error ignored (smell)
}
