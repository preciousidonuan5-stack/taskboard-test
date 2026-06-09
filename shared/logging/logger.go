package logging

import (
	"encoding/json"
	"log"
	"net/http"
	"os"
	"time"

	"crypto/rand"
	"encoding/hex"
)

var logger = log.New(os.Stdout, "", 0)

type logEntry struct {
	Level     string `json:"level"`
	Msg       string `json:"msg"`
	RequestID string `json:"requestId,omitempty"`
	Method    string `json:"method,omitempty"`
	Path      string `json:"path,omitempty"`
	Status    int    `json:"status,omitempty"`
	Duration  int64  `json:"duration_ms,omitempty"`
	Timestamp string `json:"ts"`
}

// Info logs an info-level JSON message.
func Info(msg string) {
	entry := logEntry{Level: "info", Msg: msg, Timestamp: time.Now().UTC().Format(time.RFC3339)}
	data, _ := json.Marshal(entry)
	logger.Println(string(data))
}

// Error logs an error-level JSON message.
func Error(msg string) {
	entry := logEntry{Level: "error", Msg: msg, Timestamp: time.Now().UTC().Format(time.RFC3339)}
	data, _ := json.Marshal(entry)
	logger.Println(string(data))
}

// RequestLogger middleware logs every HTTP request as structured JSON.
func RequestLogger(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()

		requestID := r.Header.Get("X-Request-Id")
		if requestID == "" {
			requestID = generateRequestID()
		}
		w.Header().Set("X-Request-Id", requestID)

		sw := &statusWriter{ResponseWriter: w, status: 200}
		next.ServeHTTP(sw, r)

		entry := logEntry{
			Level:     "info",
			Msg:       "request completed",
			RequestID: requestID,
			Method:    r.Method,
			Path:      r.URL.Path,
			Status:    sw.status,
			Duration:  time.Since(start).Milliseconds(),
			Timestamp: time.Now().UTC().Format(time.RFC3339),
		}
		data, _ := json.Marshal(entry)
		logger.Println(string(data))
	})
}

type statusWriter struct {
	http.ResponseWriter
	status int
}

func (w *statusWriter) WriteHeader(code int) {
	w.status = code
	w.ResponseWriter.WriteHeader(code)
}

func generateRequestID() string {
	b := make([]byte, 8)
	rand.Read(b)
	return "req-" + hex.EncodeToString(b)
}
