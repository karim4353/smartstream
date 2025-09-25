package main

import (
    "context"
    "encoding/json"
    "fmt"
    "log"
    "net/http"
    "os"
    "time"

    "github.com/nats-io/nats.go"
    "github.com/rs/zerolog"
    "github.com/rs/zerolog/log"
)

type Event struct {
    DeviceID string  `json:"device_id"`
    Value    float64 `json:"value"`
    Ts       int64   `json:"ts"`
}

func main() {
    zerolog.TimeFieldFormat = time.RFC3339
    logger := zerolog.New(os.Stdout).With().Timestamp().Logger()

    natsURL := os.Getenv("NATS_URL")
    if natsURL == "" {
        natsURL = "nats://127.0.0.1:4222"
    }
    nc, err := nats.Connect(natsURL)
    if err != nil {
        logger.Fatal().Err(err).Msg("nats connect failed")
    }
    defer nc.Drain()

    http.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
        w.WriteHeader(200); w.Write([]byte("ok"))
    })

    http.HandleFunc("/ingest", func(w http.ResponseWriter, r *http.Request) {
        var e Event
        if err := json.NewDecoder(r.Body).Decode(&e); err != nil {
            http.Error(w, "bad request", 400); return
        }
        b, _ := json.Marshal(e)
        if err := nc.Publish("events", b); err != nil {
            http.Error(w, "publish failed", 500); return
        }
        w.WriteHeader(202)
        fmt.Fprintf(w, "accepted")
    })

    port := "8081"
    logger.Info().Msgf("ingestion listening on %s", port)
    srv := &http.Server{Addr: ":"+port}

    go func(){ logger.Fatal().Err(srv.ListenAndServe()).Msg("") }()
    select{}
}
