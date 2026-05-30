package main

import (
	"embed"
	"flag"
	"fmt"
	"log"
	"net/http"
)

//go:embed index.html
var staticFS embed.FS

var indexHTML string

func main() {
	port := flag.Int("port", 2753, "server port")
	flag.Parse()

	data, err := staticFS.ReadFile("index.html")
	if err != nil {
		log.Fatal(err)
	}
	indexHTML = string(data)

	db, err := InitDB("ramen.db")
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	s := &Server{DB: db}
	mux := s.RegisterRoutes()

	addr := fmt.Sprintf(":%d", *port)
	log.Printf("🍜 拉面店管理工具启动在 http://localhost%s", addr)
	if err := http.ListenAndServe(addr, corsMiddleware(mux)); err != nil {
		log.Fatal(err)
	}
}

func corsMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusOK)
			return
		}
		next.ServeHTTP(w, r)
	})
}
