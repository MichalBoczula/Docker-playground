package main

import (
    "encoding/json"
    "log"
    "net/http"
    "os"
    "strings"
)

func main() {
    http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
        w.Header().Set("Access-Control-Allow-Origin", "http://localhost:8081")
        w.Header().Set("Access-Control-Allow-Methods", "GET, OPTIONS")
        w.Header().Set("Access-Control-Allow-Headers", "Content-Type")

        if r.Method == http.MethodOptions {
            w.WriteHeader(http.StatusNoContent)
            return
        }
        if r.Method != http.MethodGet {
            http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
            return
        }

        envVars := make(map[string]string)
        for _, e := range os.Environ() {
            pair := strings.SplitN(e, "=", 2)
            if len(pair) == 2 {
                envVars[pair[0]] = pair[1]
            }
        }

        w.Header().Set("Content-Type", "application/json")
        if err := json.NewEncoder(w).Encode(envVars); err != nil {
            http.Error(w, err.Error(), http.StatusInternalServerError)
        }
    })

    log.Println("Server listening on :8080")
    if err := http.ListenAndServe(":8080", nil); err != nil {
        log.Fatal(err)
    }
}
