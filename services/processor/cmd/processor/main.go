package main

import (
    "bytes"
    "context"
    "database/sql"
    "encoding/json"
    "fmt"
    "net/http"
    "os"
    "time"

    _ "github.com/lib/pq"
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
    if natsURL == "" { natsURL = "nats://127.0.0.1:4222" }

    nc, err := nats.Connect(natsURL)
    if err != nil { logger.Fatal().Err(err).Msg("nats connect failed") }
    defer nc.Drain()

    pg := os.Getenv("POSTGRES_DSN")
    if pg == "" { pg = "postgres://dev:devpass@localhost:5432/analytics?sslmode=disable" }
    // create table if needed
    db, err := sql.Open("postgres", pg)
    if err != nil { logger.Fatal().Err(err).Msg("postgres open") }
    defer db.Close()
    // simple schema creation (idempotent)
    db.Exec(`CREATE TABLE IF NOT EXISTS events (device_id text, value double precision, ts bigint);`)
    db.Exec(`CREATE TABLE IF NOT EXISTS aggregates (device_id text primary key, last_value double precision, count bigint);`)

    // subscribe
    _, err = nc.Subscribe("events", func(m *nats.Msg) {
        var e Event
        if err := json.Unmarshal(m.Data, &e); err != nil { return }
        // enrich: add processing time
        e.Ts = e.Ts
        // write to store via HTTP
        b, _ := json.Marshal(e)
        http.Post("http://store:8082/write", "application/json", bytes.NewBuffer(b))
        // update aggregate directly in Postgres as simple example
        _, _ = db.Exec(`INSERT INTO aggregates (device_id,last_value,count) VALUES ($1,$2,1) ON CONFLICT (device_id) DO UPDATE SET last_value=EXCLUDED.last_value, count=aggregates.count+1`, e.DeviceID, e.Value)
    })
    if err != nil { logger.Fatal().Err(err).Msg("nats subscribe") }

    // expose simple health and metrics for Prometheus scraping
    http.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request){ w.Write([]byte("ok")) })
    http.HandleFunc("/metrics", func(w http.ResponseWriter, r *http.Request){ w.Write([]byte("# metrics placeholder\n")) })

    port := "8084"
    logger.Info().Msgf("processor listening on %s", port)
    http.ListenAndServe(":"+port, nil)
}
