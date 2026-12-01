package main

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"regexp"
	"strings"
	"syscall"
	"time"

	"github.com/minio/minio-go/v7"
	"github.com/minio/minio-go/v7/pkg/credentials"
)

type server struct {
	s3     *minio.Client
	bucket string
}

type keyedHandler func(w http.ResponseWriter, r *http.Request, apiKey string)

var apiKeyPattern = regexp.MustCompile(`^[A-Za-z0-9_-]+$`)

func main() {
	addr := env("ADDR", "0.0.0.0:8000")
	endpoint := env("S3_ENDPOINT", "localhost:9000")

	client, err := minio.New(endpoint, &minio.Options{
		Creds:  credentials.NewStaticV4(env("S3_ACCESS_KEY", "minioadmin"), env("S3_SECRET_KEY", "minioadmin"), ""),
		Secure: env("S3_SECURE", "false") == "true",
		Region: env("S3_REGION", "us-east-1"),
	})
	if err != nil {
		slog.Error("s3 client", "err", err)
		os.Exit(1)
	}

	s := &server{s3: client, bucket: env("S3_BUCKET", "docvault")}

	mux := http.NewServeMux()
	mux.HandleFunc("POST /api/v1/documents", auth(s.uploadDocument))
	mux.HandleFunc("GET /api/v1/documents", auth(s.listDocuments))
	mux.HandleFunc("GET /api/v1/documents/{doc_id}/url", auth(s.documentURL))
	mux.HandleFunc("POST /api/v1/analytics/rebuild", auth(s.rebuildAnalytics))

	srv := &http.Server{
		Addr:              addr,
		Handler:           mux,
		ReadHeaderTimeout: 10 * time.Second,
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	go func() {
		slog.Info("listening", "addr", addr, "s3", endpoint, "bucket", s.bucket)
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			slog.Error("listen", "err", err)
			os.Exit(1)
		}
	}()

	<-ctx.Done()
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	_ = srv.Shutdown(shutdownCtx)
}

func auth(h keyedHandler) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		key := r.Header.Get("X-API-Key")
		if !apiKeyPattern.MatchString(key) {
			writeError(w, http.StatusUnauthorized, "UNAUTHORIZED")
			return
		}
		h(w, r, key)
	}
}

func writeJSON(w http.ResponseWriter, status int, body any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	enc := json.NewEncoder(w)
	enc.SetEscapeHTML(false)
	_ = enc.Encode(body)
}

func writeError(w http.ResponseWriter, status int, code string) {
	writeJSON(w, status, map[string]string{"error": code})
}

func internalError(w http.ResponseWriter, r *http.Request, err error) {
	slog.Error("request failed", "method", r.Method, "path", r.URL.Path, "err", err)
	writeError(w, http.StatusInternalServerError, "INTERNAL_ERROR")
}

func originalsPrefix(apiKey string) string {
	return "docs/" + apiKey + "/originals/"
}

func metadata(info minio.ObjectInfo, name string) string {
	for k, v := range info.UserMetadata {
		if strings.EqualFold(k, name) || strings.EqualFold(k, "X-Amz-Meta-"+name) {
			return v
		}
	}
	return ""
}

func env(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
