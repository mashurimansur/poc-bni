package main

import (
	"fmt"
	"log"
	"net/http"
	"strconv"
	"time"

	"github.com/poc-bni/personalize-service/config"
	"github.com/poc-bni/personalize-service/internal/handler"
	"github.com/poc-bni/personalize-service/internal/metrics"
	"github.com/poc-bni/personalize-service/internal/middleware"
	"github.com/prometheus/client_golang/prometheus/promhttp"
	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
)

func buildLogger() *zap.Logger {
	cfg := zap.NewProductionConfig()
	cfg.EncoderConfig.TimeKey = "timestamp"
	cfg.EncoderConfig.EncodeTime = zapcore.TimeEncoderOfLayout(time.RFC3339)
	cfg.EncoderConfig.LevelKey = "level"
	cfg.EncoderConfig.MessageKey = "msg"
	logger, err := cfg.Build()
	if err != nil {
		log.Fatalf("failed to build logger: %v", err)
	}
	return logger
}

// prometheusMiddleware records Prometheus metrics for every request.
func prometheusMiddleware(serviceName string, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()

		// Wrap to capture status code
		type statusCapture struct {
			http.ResponseWriter
			code int
		}
		sc := &statusCapture{ResponseWriter: w, code: http.StatusOK}
		sc.ResponseWriter = w
		origWrite := func(code int) {
			sc.code = code
			w.WriteHeader(code)
		}
		_ = origWrite // used via sc below

		// Use a simple wrapper inline
		wrapped := &simpleCapture{ResponseWriter: w, statusCode: http.StatusOK}
		next.ServeHTTP(wrapped, r)

		duration := time.Since(start).Seconds()
		statusStr := strconv.Itoa(wrapped.statusCode)
		metrics.HttpRequestsTotal.WithLabelValues(serviceName, r.Method, r.URL.Path, statusStr).Inc()
		metrics.HttpRequestDuration.WithLabelValues(serviceName, r.Method, r.URL.Path).Observe(duration)
	})
}

type simpleCapture struct {
	http.ResponseWriter
	statusCode int
}

func (sc *simpleCapture) WriteHeader(code int) {
	sc.statusCode = code
	sc.ResponseWriter.WriteHeader(code)
}

func main() {
	cfg := config.Load("personalize-service")
	logger := buildLogger()
	defer logger.Sync()

	logger.Info("starting personalize-service",
		zap.String("port", cfg.AppPort),
		zap.String("env", cfg.AppEnv),
	)

	mux := http.NewServeMux()
	mux.HandleFunc("/api/personalize/age", handler.GetPersonalizeByAge)
	mux.HandleFunc("/api/personalize/location", handler.GetPersonalizeByLocation)
	mux.Handle("/metrics", promhttp.Handler())
	mux.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		fmt.Fprint(w, `{"status":"ok"}`)
	})

	// Chain: Prometheus metrics → JSON logger → handler
	chain := prometheusMiddleware(cfg.AppName,
		middleware.Logger(cfg.AppName, logger)(mux),
	)

	addr := ":" + cfg.AppPort
	srv := &http.Server{
		Addr:         addr,
		Handler:      chain,
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 15 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	logger.Info("personalize-service listening", zap.String("addr", addr))
	if err := srv.ListenAndServe(); err != nil {
		logger.Fatal("server error", zap.Error(err))
	}
}
