package main
import (
    "net/http"
    "github.com/rs/zerolog"
)
func main(){
    zerolog.TimeFieldFormat = "2006-01-02T15:04:05Z07:00"
    http.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request){ w.Write([]byte("ok")) })
    http.ListenAndServe(":8086", nil)
}
