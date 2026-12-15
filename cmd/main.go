package main

import (
	"context"
	"log"
	"net/http"
	"time"

	"repeater/cmd/clients"
	"repeater/cmd/database"
	"repeater/cmd/handlers"
	"repeater/pkg/repository"
)

func main() {
	repository.DB = database.Init()
	db, err := repository.DB.DB()
	if err != nil {
		log.Fatal(err)
	}
	bot := clients.Init()
	mux := http.NewServeMux()
	mux.HandleFunc("GET /ready", func(w http.ResponseWriter, r *http.Request) {
		ctx, cancel := context.WithTimeout(r.Context(), time.Second)
		defer cancel()
		if db.PingContext(ctx) != nil {
			w.WriteHeader(http.StatusServiceUnavailable)
			return
		}
		w.WriteHeader(http.StatusNoContent)
	})
	server := http.Server{Addr: ":8080", Handler: mux, ReadHeaderTimeout: 5 * time.Second}
	go func() { log.Fatal(server.ListenAndServe()) }()
	handlers.Init(bot)
}
