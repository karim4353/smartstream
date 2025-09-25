package main

import (
    "encoding/json"
    "fmt"
    "net/http"
    "os"
    "time"

    "github.com/nats-io/nats.go"
    _ "github.com/lib/pq"
    "github.com/rs/zerolog"
    "github.com/rs/zerolog/log"
)

type Agg struct {
    DeviceID string `json:"device_id"`
    LastValue float64 `json:"last_value"`
    Count int64 `json:"count"`
}

func main(){
    zerolog.TimeFieldFormat = time.RFC3339
    logger := zerolog.New(os.Stdout).With().Timestamp().Logger()
    natsURL := os.Getenv("NATS_URL")
    if natsURL == "" { natsURL = "nats://127.0.0.1:4222" }
    nc, _ := nats.Connect(natsURL)

    // simple in-memory latest events for SSE demo
    updates := make(chan []byte, 100)
    nc.Subscribe("events", func(m *nats.Msg){
        // forward to SSE clients
        select{ case updates <- m.Data: default: }
    })

    http.HandleFunc("/api/metrics", func(w http.ResponseWriter, r *http.Request){
        // placeholder static response
        res := []Agg{{DeviceID:"devA", LastValue:12.3, Count:5}}
        json.NewEncoder(w).Encode(res)
    })

    http.HandleFunc("/api/stream", func(w http.ResponseWriter, r *http.Request){
        w.Header().Set("Content-Type","text/event-stream")
        flusher, ok := w.(http.Flusher)
        if !ok { http.Error(w,"streaming unsupported",500); return }
        notify := w.(http.CloseNotifier).CloseNotify()
        for {
            select {
            case b := <-updates:
                fmt.Fprintf(w, "data: %s\n\n", string(b))
                flusher.Flush()
            case <-notify:
                return
            case <-time.After(30*time.Second):
                fmt.Fprintf(w,": ping\n\n")
                flusher.Flush()
            }
        }
    })

    http.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request){ w.Write([]byte("ok")) })
    logger.Info().Msg("api listening on 8080")
    http.ListenAndServe(":8080", nil)
}
