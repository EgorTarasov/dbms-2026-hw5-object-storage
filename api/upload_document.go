package main

import (
	"mime"
	"net/http"
	"path/filepath"
	"strings"

	"github.com/google/uuid"
	"github.com/minio/minio-go/v7"
)

const maxUploadBytes = 100 << 20

func (s *server) uploadDocument(w http.ResponseWriter, r *http.Request, apiKey string) {
	r.Body = http.MaxBytesReader(w, r.Body, maxUploadBytes)

	file, header, err := r.FormFile("file")
	if err != nil {
		writeError(w, http.StatusBadRequest, "FILE_REQUIRED")
		return
	}
	defer file.Close()

	filename := filepath.Base(header.Filename)
	mediaType, _, _ := mime.ParseMediaType(header.Header.Get("Content-Type"))
	if mediaType != "application/pdf" || !strings.EqualFold(filepath.Ext(filename), ".pdf") {
		writeError(w, http.StatusUnsupportedMediaType, "UNSUPPORTED_FORMAT")
		return
	}

	docID := uuid.NewString()
	_, err = s.s3.PutObject(r.Context(), s.bucket, originalsPrefix(apiKey)+docID+".pdf", file, header.Size,
		minio.PutObjectOptions{
			ContentType: "application/pdf",
			UserMetadata: map[string]string{
				"owner":    apiKey,
				"filename": filename,
			},
			UserTags: map[string]string{
				"type":       "original",
				"visibility": "private",
			},
		})
	if err != nil {
		internalError(w, r, err)
		return
	}

	writeJSON(w, http.StatusCreated, map[string]string{
		"doc_id":   docID,
		"filename": filename,
	})
}
