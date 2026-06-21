package main

import (
 "log"
 "net/http"

 "github.com/yourorg/internal-print-estimator/internal/web"
)

func main() {
 router := web.NewRouter()

 addr := ":8080"
 log.Printf("starting internal-print-estimator on %s", addr)

 if err := http.ListenAndServe(addr, router); err != nil {
  log.Fatal(err)
 }
}
