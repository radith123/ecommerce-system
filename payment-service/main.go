package main

import (
    "log"
    "net/http"
)

func main() {
    http.HandleFunc("/pay", func(w http.ResponseWriter, r *http.Request) {
        w.WriteHeader(http.StatusOK)
    })

    log.Println("payment service running on :8081")
    http.ListenAndServe(":8081", nil)
}