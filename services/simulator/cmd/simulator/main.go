package main

import (
    "bytes"
    "encoding/json"
    "flag"
    "fmt"
    "math/rand"
    "net/http"
    "os"
    "time"
)

func main(){
    var rate int; var fleet int; var url string
    flag.IntVar(&rate, "r", 1, "events per second")
    flag.IntVar(&fleet, "fleet", 5, "number of devices")
    flag.StringVar(&url, "url", "http://ingestion:8081/ingest", "ingestion endpoint")
    flag.Parse()
    rand.Seed(time.Now().UnixNano())
    for i:=0;i<fleet;i++{
        go func(id int){
            for {
                e := map[string]interface{}{"device_id": fmt.Sprintf("dev-%d", id), "value": rand.Float64()*100, "ts": time.Now().Unix()}
                b,_ := json.Marshal(e)
                http.Post(url, "application/json", bytes.NewBuffer(b))
                time.Sleep(time.Second/time.Duration(rate))
            }
        }(i+1)
    }
    // run forever
    select{}
}
