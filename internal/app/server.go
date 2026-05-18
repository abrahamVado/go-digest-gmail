package app

import (
	"context"
	"fmt"
	"net/http"
	"os/signal"
	"syscall"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/abrahamvado/gmail-raw-ingestion-api/internal/config"
	"github.com/abrahamvado/gmail-raw-ingestion-api/internal/httpx"
	"github.com/abrahamvado/gmail-raw-ingestion-api/internal/middleware"
	"github.com/abrahamvado/gmail-raw-ingestion-api/internal/modules/rawemails"
)

type Server struct {
	cfg  config.Config
	pool *pgxpool.Pool
}

func NewServer(cfg config.Config, pool *pgxpool.Pool) *Server { return &Server{cfg: cfg, pool: pool} }

func (s *Server) Run() error {
	if s.cfg.AppEnv == "production" {
		gin.SetMode(gin.ReleaseMode)
	}

	r := gin.New()
	r.Use(gin.Recovery(), requestID(), secureHeaders())

	repo := rawemails.NewRepository(s.pool)
	handler := rawemails.NewHandler(repo, s.cfg.WorkerClaimTTLMinutes)

	r.GET("/health", func(c *gin.Context) {
		httpx.OK(c, gin.H{"status": "ok", "time": time.Now().UTC().Format(time.RFC3339)})
	})

	api := r.Group("/api/v1")
	ingest := api.Group("")
	ingest.Use(middleware.BearerAuth(s.cfg.IngestAPIKey))
	ingest.POST("/raw-emails", handler.CreateRawEmail)

	worker := api.Group("")
	worker.Use(middleware.BearerAuth(s.cfg.WorkerAPIKey))
	worker.GET("/jobs/next", handler.NextJob)
	worker.POST("/jobs/:job_id/claim", handler.ClaimJob)
	worker.GET("/jobs/:job_id/raw", handler.RawJob)
	worker.POST("/jobs/:job_id/result", handler.SubmitResult)
	worker.POST("/jobs/:job_id/fail", handler.FailJob)

	srv := &http.Server{
		Addr:              fmt.Sprintf(":%s", s.cfg.AppPort),
		Handler:           r,
		ReadHeaderTimeout: time.Duration(s.cfg.ReadHeaderTimeout) * time.Second,
		ReadTimeout:       time.Duration(s.cfg.ReadTimeoutSeconds) * time.Second,
		WriteTimeout:      time.Duration(s.cfg.WriteTimeoutSeconds) * time.Second,
		IdleTimeout:       time.Duration(s.cfg.IdleTimeoutSeconds) * time.Second,
	}

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	errCh := make(chan error, 1)
	go func() {
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			errCh <- err
			return
		}
		errCh <- nil
	}()

	select {
	case err := <-errCh:
		return err
	case <-ctx.Done():
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		return srv.Shutdown(shutdownCtx)
	}
}

func requestID() gin.HandlerFunc {
	return func(c *gin.Context) {
		requestID := c.GetHeader("X-Request-ID")
		if requestID == "" {
			requestID = fmt.Sprintf("%d", time.Now().UnixNano())
		}
		c.Header("X-Request-ID", requestID)
		c.Set("request_id", requestID)
		c.Next()
	}
}

func secureHeaders() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Header("X-Frame-Options", "DENY")
		c.Header("X-Content-Type-Options", "nosniff")
		c.Header("Referrer-Policy", "no-referrer")
		c.Header("Permissions-Policy", "camera=(), microphone=(), geolocation=()")
		c.Next()
	}
}
