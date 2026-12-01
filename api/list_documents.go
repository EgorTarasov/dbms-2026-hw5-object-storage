package main

import (
	"net/http"
	"path"
	"strings"
	"time"

	"github.com/minio/minio-go/v7"
)

type document struct {
	DocID      string `json:"doc_id"`
	Filename   string `json:"filename"`
	Size       int64  `json:"size"`
	UploadedAt string `json:"uploaded_at"`
}

func (s *server) listDocuments(w http.ResponseWriter, r *http.Request, apiKey string) {
	documents := []document{}

	for obj := range s.s3.ListObjects(r.Context(), s.bucket, minio.ListObjectsOptions{
		Prefix:    originalsPrefix(apiKey),
		Recursive: true,
	}) {
		if obj.Err != nil {
			internalError(w, r, obj.Err)
			return
		}
		if !strings.HasSuffix(obj.Key, ".pdf") {
			continue
		}

		info, err := s.s3.StatObject(r.Context(), s.bucket, obj.Key, minio.StatObjectOptions{})
		if err != nil {
			internalError(w, r, err)
			return
		}

		documents = append(documents, document{
			DocID:      strings.TrimSuffix(path.Base(obj.Key), ".pdf"),
			Filename:   metadata(info, "filename"),
			Size:       obj.Size,
			UploadedAt: obj.LastModified.UTC().Format(time.RFC3339),
		})
	}

	writeJSON(w, http.StatusOK, map[string][]document{"documents": documents})
}
