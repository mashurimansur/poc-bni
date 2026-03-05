package middleware

import (
	"bytes"
	"compress/gzip"
	"encoding/json"
	"io"
	"net"
	"net/http"
	"strings"
	"time"

	"github.com/google/uuid"
	"go.uber.org/zap"
)

const maxBodySize = 10 * 1024 // 10 KB

// decompressGzip decompresses gzip-encoded bytes
func decompressGzip(data []byte) ([]byte, error) {
	reader, err := gzip.NewReader(bytes.NewReader(data))
	if err != nil {
		return nil, err
	}
	defer reader.Close()
	return io.ReadAll(reader)
}

// responseCapture wraps http.ResponseWriter to capture status code and response body.
type responseCapture struct {
	http.ResponseWriter
	statusCode int
	body       bytes.Buffer
}

func newResponseCapture(w http.ResponseWriter) *responseCapture {
	return &responseCapture{ResponseWriter: w, statusCode: http.StatusOK}
}

func (rc *responseCapture) WriteHeader(code int) {
	rc.statusCode = code
	rc.ResponseWriter.WriteHeader(code)
}

func (rc *responseCapture) Write(b []byte) (int, error) {
	rc.body.Write(b)
	return rc.ResponseWriter.Write(b)
}

// Logger is an HTTP middleware that emits one structured JSON log line per request.
// Logged fields: timestamp, level, service, request_id, method, path,
//
//	client_ip, user_agent, request_body, status_code, response_body, latency_ms.
func Logger(serviceName string, logger *zap.Logger) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			start := time.Now()
			requestID := uuid.New().String()

			// ── CLIENT IP ────────────────────────────────────────────────────────
			clientIP := r.Header.Get("X-Forwarded-For")
			if clientIP == "" {
				clientIP = r.Header.Get("X-Real-Ip")
			}
			if clientIP == "" {
				clientIP, _, _ = net.SplitHostPort(r.RemoteAddr)
			}

			// ── REQUEST BODY ─────────────────────────────────────────────────────
			var reqBody interface{}
			if r.Body != nil && r.ContentLength != 0 {
				limited := io.LimitReader(r.Body, maxBodySize)
				raw, err := io.ReadAll(limited)
				if err == nil {
					r.Body = io.NopCloser(bytes.NewReader(raw))
					var parsed interface{}
					if json.Unmarshal(raw, &parsed) == nil {
						reqBody = parsed
					} else {
						reqBody = string(raw)
					}
				}
			}

			// ── EXECUTE HANDLER ──────────────────────────────────────────────────
			rc := newResponseCapture(w)
			rc.Header().Set("X-Request-ID", requestID)
			next.ServeHTTP(rc, r)

			// ── RESPONSE BODY ────────────────────────────────────────────────────
			var respBody interface{}
			// Skip detailed logging for /metrics endpoint (Prometheus metrics are gzip-compressed)
			if !strings.HasPrefix(r.URL.Path, "/metrics") && rc.body.Len() > 0 {
				respBodyBytes := rc.body.Bytes()

				// Handle gzip-compressed responses
				contentEncoding := rc.Header().Get("Content-Encoding")
				if contentEncoding == "gzip" {
					if decompressed, err := decompressGzip(respBodyBytes); err == nil {
						respBodyBytes = decompressed
					}
				}

				var parsed interface{}
				if json.Unmarshal(respBodyBytes, &parsed) == nil {
					respBody = parsed
				} else {
					respBody = string(respBodyBytes)
				}
			} else if strings.HasPrefix(r.URL.Path, "/metrics") {
				respBody = "[metrics endpoint - binary data]"
			}

			latencyMs := float64(time.Since(start).Microseconds()) / 1000.0

			// ── LOG ──────────────────────────────────────────────────────────────
			fields := []zap.Field{
				zap.String("service", serviceName),
				zap.String("request_id", requestID),
				zap.String("method", r.Method),
				zap.String("path", r.URL.RequestURI()),
				zap.String("client_ip", clientIP),
				zap.String("user_agent", r.UserAgent()),
				zap.Any("request_body", reqBody),
				zap.Int("status_code", rc.statusCode),
				zap.Any("response_body", respBody),
				zap.Float64("latency_ms", latencyMs),
			}

			if rc.statusCode >= 500 {
				logger.Error("request completed", fields...)
			} else {
				logger.Info("request completed", fields...)
			}
		})
	}
}
