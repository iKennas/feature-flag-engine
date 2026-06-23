package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"time"

	"github.com/iKennas/feature-flag-engine/api/internal/flags"
	"github.com/iKennas/feature-flag-engine/api/internal/pubsub"
	"github.com/redis/go-redis/v9"
)

func main() {
	redisURL := envOr("REDIS_URL", "redis://localhost:6379")
	opt, err := redis.ParseURL(redisURL)
	if err != nil {
		log.Fatal(err)
	}
	rdb := redis.NewClient(opt)
	ctx := context.Background()
	if err := rdb.Ping(ctx).Err(); err != nil {
		log.Fatalf("redis unavailable: %v", err)
	}

	store := flags.NewStore(rdb)
	broadcaster := pubsub.New(rdb)
	mux := http.NewServeMux()

	mux.HandleFunc("GET /health", func(w http.ResponseWriter, _ *http.Request) {
		writeJSON(w, map[string]string{"status": "ok"})
	})

	mux.HandleFunc("GET /flags", func(w http.ResponseWriter, r *http.Request) {
		list, err := store.List(r.Context())
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		writeJSON(w, list)
	})

	mux.HandleFunc("POST /flags", func(w http.ResponseWriter, r *http.Request) {
		var flag flags.Flag
		if err := json.NewDecoder(r.Body).Decode(&flag); err != nil {
			http.Error(w, "invalid json", http.StatusBadRequest)
			return
		}
		if err := flags.Validate(flag); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		saved, err := store.Upsert(r.Context(), flag)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		_ = broadcaster.Publish(r.Context(), map[string]any{"type": "flag_updated", "flag": saved})
		writeJSON(w, saved)
	})

	mux.HandleFunc("GET /flags/evaluate", func(w http.ResponseWriter, r *http.Request) {
		key := r.URL.Query().Get("key")
		userID := r.URL.Query().Get("user_id")
		if key == "" || userID == "" {
			http.Error(w, "key and user_id required", http.StatusBadRequest)
			return
		}
		list, err := store.List(r.Context())
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		for _, f := range list {
			if f.Key == key {
				enabled, variant := flags.Evaluate(f, userID)
				writeJSON(w, map[string]any{"key": key, "enabled": enabled, "variant": variant})
				return
			}
		}
		http.Error(w, "flag not found", http.StatusNotFound)
	})

	mux.HandleFunc("GET /flags/stream", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/event-stream")
		w.Header().Set("Cache-Control", "no-cache")
		w.Header().Set("Connection", "keep-alive")
		w.Header().Set("Access-Control-Allow-Origin", "*")

		flusher, ok := w.(http.Flusher)
		if !ok {
			http.Error(w, "streaming unsupported", http.StatusInternalServerError)
			return
		}

		sub := broadcaster.Subscribe(r.Context())
		defer sub.Close()
		ch := sub.Channel()

		fmt.Fprintf(w, "event: connected\ndata: {}\n\n")
		flusher.Flush()

		for {
			select {
			case <-r.Context().Done():
				return
			case msg, open := <-ch:
				if !open {
					return
				}
				fmt.Fprintf(w, "event: flag_update\ndata: %s\n\n", msg.Payload)
				flusher.Flush()
			}
		}
	})

	addr := envOr("PORT", "8080")
	log.Printf("feature-flag API listening on :%s", addr)
	server := &http.Server{Addr: ":" + addr, Handler: withCORS(mux), ReadHeaderTimeout: 5 * time.Second}
	log.Fatal(server.ListenAndServe())
}

func withCORS(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		next.ServeHTTP(w, r)
	})
}

func writeJSON(w http.ResponseWriter, v any) {
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(v)
}

func envOr(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
