package main

import (
    "database/sql"
    "fmt"
    "os"
    _ "github.com/lib/pq"
)

func main(){
    dsn := os.Getenv("POSTGRES_DSN")
    if dsn=="" { dsn = "postgres://dev:devpass@localhost:5432/analytics?sslmode=disable" }
    db, err := sql.Open("postgres", dsn)
    if err!=nil{ panic(err) }
    defer db.Close()
    rows, err := db.Query(`SELECT device_id, avg(value) FROM events GROUP BY device_id`)
    if err!=nil{ panic(err) }
    defer rows.Close()
    for rows.Next(){
        var id string; var avg float64
        rows.Scan(&id,&avg)
        fmt.Printf("device=%s avg=%f\n", id, avg)
    }
}
