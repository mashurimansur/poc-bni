package main

import (
	"fmt"
	"log"
	"net/http"
	"strconv"
	"time"

	"github.com/poc-bni/user-service/config"
	"github.com/poc-bni/user-service/internal/handler"
	"github.com/poc-bni/user-service/internal/metrics"
	"github.com/poc-bni/user-service/internal/middleware"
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

type simpleCapture struct {
	http.ResponseWriter
	statusCode int
}

func (sc *simpleCapture) WriteHeader(code int) {
	sc.statusCode = code
	sc.ResponseWriter.WriteHeader(code)
}

func prometheusMiddleware(serviceName string, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		wrapped := &simpleCapture{ResponseWriter: w, statusCode: http.StatusOK}
		next.ServeHTTP(wrapped, r)
		duration := time.Since(start).Seconds()
		statusStr := strconv.Itoa(wrapped.statusCode)
		metrics.HttpRequestsTotal.WithLabelValues(serviceName, r.Method, r.URL.Path, statusStr).Inc()
		metrics.HttpRequestDuration.WithLabelValues(serviceName, r.Method, r.URL.Path).Observe(duration)
	})
}

func main() {
	cfg := config.Load("user-service")
	logger := buildLogger()
	defer logger.Sync()

	logger.Info("starting user-service",
		zap.String("port", cfg.AppPort),
		zap.String("env", cfg.AppEnv),
	)

	mux := http.NewServeMux()
	mux.HandleFunc("/api/user", handler.GetUser)
	mux.HandleFunc("/api/user/register", handler.RegisterUser)
	mux.Handle("/metrics", promhttp.Handler())
	mux.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		fmt.Fprint(w, `{"status":"ok"}`)
	})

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

	logger.Info("user-service listening", zap.String("addr", addr))
	if err := srv.ListenAndServe(); err != nil {
		logger.Fatal("server error", zap.Error(err))
	}
}
