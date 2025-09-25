package main

import (
    "database/sql"
    "encoding/json"
    "net/http"
    "os"
    "time"

    _ "github.com/lib/pq"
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
    pg := os.Getenv("POSTGRES_DSN")
    if pg == "" { pg = "postgres://dev:devpass@localhost:5432/analytics?sslmode=disable" }
    db, err := sql.Open("postgres", pg)
    if err != nil { logger.Fatal().Err(err).Msg("postgres open") }
    defer db.Close()
    db.Exec(`CREATE TABLE IF NOT EXISTS events (device_id text, value double precision, ts bigint);`)

    http.HandleFunc("/write", func(w http.ResponseWriter, r *http.Request) {
        var e Event
        if err := json.NewDecoder(r.Body).Decode(&e); err != nil { http.Error(w, "bad request", 400); return }
        _, err := db.Exec(`INSERT INTO events (device_id,value,ts) VALUES ($1,$2,$3)`, e.DeviceID, e.Value, e.Ts)
        if err != nil { http.Error(w, "db error", 500); return }
        w.WriteHeader(200)
    })

    http.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request){ w.Write([]byte("ok")) })
    http.HandleFunc("/metrics", func(w http.ResponseWriter, r *http.Request){ w.Write([]byte("# metrics\n")) })
    port := "8082"
    logger.Info().Msgf("store listening on %s", port)
    http.ListenAndServe(":"+port, nil)
}
