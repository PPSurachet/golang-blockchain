package main

import (
	"context"
	"log"
	"net/http"
	"time"
)

const (
	chainFilePath = "data/chain.json"
	dbFilePath    = "data/chants.db"
)

func main() {
	repo, err := NewChantRepository(dbFilePath)
	if err != nil {
		log.Fatalf("init db failed: %v", err)
	}

	chainStore, err := NewChainStore(chainFilePath)
	if err != nil {
		log.Fatalf("init chain failed: %v", err)
	}

	service := NewChantService(repo, chainStore)
	if err := service.SyncChantsFromChain(context.Background()); err != nil {
		log.Fatalf("sync chants from chain failed: %v", err)
	}

	h := NewHTTPHandler(service)
	mux := http.NewServeMux()
	h.RegisterRoutes(mux)

	addr := ":8080"
	log.Printf("chant API listening at http://localhost%s", addr)
	if err := http.ListenAndServe(addr, loggingMiddleware(mux)); err != nil {
		log.Fatal(err)
	}
}

func loggingMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		next.ServeHTTP(w, r)
		log.Printf("%s %s (%s)", r.Method, r.URL.Path, time.Since(start).Truncate(time.Millisecond))
	})
}
