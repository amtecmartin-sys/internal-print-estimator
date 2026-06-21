package web

import "net/http"

func NewRouter() http.Handler {
 mux := http.NewServeMux()

 mux.HandleFunc("/", handleQuoteForm)
 mux.HandleFunc("/quote/calculate", handleQuoteCalculate)

 return mux
}
