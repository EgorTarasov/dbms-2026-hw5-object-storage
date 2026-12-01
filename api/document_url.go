package main

import (
	"net/http"
	"time"

	"github.com/minio/minio-go/v7"
)

const presignTTL = time.Hour

func (s *server) documentURL(w http.ResponseWriter, r *http.Request, apiKey string) {
	key := originalsPrefix(apiKey) + r.PathValue("doc_id") + ".pdf"

	info, err := s.s3.StatObject(r.Context(), s.bucket, key, minio.StatObjectOptions{})
	if err != nil {
		if minio.ToErrorResponse(err).StatusCode == http.StatusNotFound {
			writeError(w, http.StatusNotFound, "NOT_FOUND")
			return
		}
		internalError(w, r, err)
		return
	}

	if metadata(info, "owner") != apiKey {
		writeError(w, http.StatusForbidden, "FORBIDDEN")
		return
	}

	u, err := s.s3.PresignedGetObject(r.Context(), s.bucket, key, presignTTL, nil)
	if err != nil {
		internalError(w, r, err)
		return
	}

	writeJSON(w, http.StatusOK, map[string]any{
		"url":        u.String(),
		"expires_in": int(presignTTL.Seconds()),
	})
}
