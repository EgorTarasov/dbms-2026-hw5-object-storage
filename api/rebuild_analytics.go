package main

import (
	"bytes"
	"encoding/csv"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/minio/minio-go/v7"
)

func (s *server) rebuildAnalytics(w http.ResponseWriter, r *http.Request, _ string) {
	var buf bytes.Buffer
	out := csv.NewWriter(&buf)
	_ = out.Write([]string{"owner", "type", "size_bytes"})

	for obj := range s.s3.ListObjects(r.Context(), s.bucket, minio.ListObjectsOptions{Recursive: true}) {
		if obj.Err != nil {
			internalError(w, r, obj.Err)
			return
		}

		info, err := s.s3.StatObject(r.Context(), s.bucket, obj.Key, minio.StatObjectOptions{})
		if err != nil {
			internalError(w, r, err)
			return
		}
		objTags, err := s.s3.GetObjectTagging(r.Context(), s.bucket, obj.Key, minio.GetObjectTaggingOptions{})
		if err != nil {
			internalError(w, r, err)
			return
		}

		owner := metadata(info, "owner")
		if owner == "" {
			owner = ownerFromKey(obj.Key)
		}
		_ = out.Write([]string{owner, objTags.ToMap()["type"], strconv.FormatInt(info.Size, 10)})
	}

	out.Flush()
	if err := out.Error(); err != nil {
		internalError(w, r, err)
		return
	}

	key := "analytics/" + time.Now().UTC().Format("2006-01-02") + "/audit_report.csv"
	_, err := s.s3.PutObject(r.Context(), s.bucket, key, &buf, int64(buf.Len()),
		minio.PutObjectOptions{ContentType: "text/csv"})
	if err != nil {
		internalError(w, r, err)
		return
	}

	writeJSON(w, http.StatusOK, map[string]string{"status": "ok", "key": key})
}

func ownerFromKey(key string) string {
	parts := strings.SplitN(key, "/", 3)
	if len(parts) == 3 && parts[0] == "docs" {
		return parts[1]
	}
	return ""
}
