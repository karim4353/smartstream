package main

import (
    "encoding/json"
    "net/http"
    "os"
    "time"

    "github.com/golang-jwt/jwt/v5"
    "github.com/rs/zerolog"
    "github.com/rs/zerolog/log"
)

func main(){
    zerolog.TimeFieldFormat = time.RFC3339
    logger := zerolog.New(os.Stdout).With().Timestamp().Logger()
    secret := os.Getenv("JWT_SECRET")
    if secret=="" { secret = "$[PLACEHOLDER_JWT_SECRET]" }

    http.HandleFunc("/token", func(w http.ResponseWriter, r *http.Request){
        // issue a simple token for demo
        claims := jwt.MapClaims{"sub":"demo-user","exp": time.Now().Add(1*time.Hour).Unix()}
        token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
        s, _ := token.SignedString([]byte(secret))
        json.NewEncoder(w).Encode(map[string]string{"access_token": s})
    })
    http.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request){ w.Write([]byte("ok")) })
    logger.Info().Msg("auth listening on 8083")
    http.ListenAndServe(":8083", nil)
}
