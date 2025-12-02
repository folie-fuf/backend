package main

import (
	"flag"
	"log"
	"os"
	"time"
	"strconv"

	"github.com/gin-gonic/gin"

	"api/internal/handlers"
	"api/internal/config"
	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promauto"
	"github.com/prometheus/client_golang/prometheus/promhttp"
)

var (
	httpRequestsTotal = promauto.NewCounterVec(
		prometheus.CounterOpts{
			Name: "app_http_requests_total",
			Help: "Total number of HTTP requests",
		},
		[]string{"endpoint", "status"},
	)

	httpRequestDuration = promauto.NewHistogramVec(
		prometheus.HistogramOpts{
			Name:    "http_request_duration_seconds",
			Help:    "HTTP request duration distribution",
			Buckets: []float64{0.001, 0.005, 0.01, 0.05, 0.1, 0.5, 1, 2, 5},
		},
		[]string{"endpoint"},
	)
)

func metricsMiddleware(c *gin.Context) {
	// Продолжаем обработку запроса
	start := time.Now()
	c.Next()
	duration := time.Since(start).Seconds()

	status := strconv.Itoa(c.Writer.Status())

	httpRequestsTotal.WithLabelValues(
		c.FullPath(),
		status,
	).Inc()

	httpRequestDuration.WithLabelValues(
		c.FullPath(),
	).Observe(duration)
}


func main() {
	log.SetOutput(os.Stderr)
	log.SetFlags(0)

	port := flag.String("p", "8080", "Port to run the server")
	flag.Parse()

	cfg := config.Config{
		Port:             *port,
		Error500Prob:     0.01, // 1%
		Error400Prob:     0.02, // 2%
		MinResponseTime:  10 * time.Millisecond,
		MaxResponseTime: 500 * time.Millisecond,
	}

	todoHandler := handlers.NewApiHandler(cfg)

	router := gin.Default()

	// Middleware
	router.Use(metricsMiddleware)

	v1 := router.Group("/api/v1")
	{
		v1.GET("/ping", todoHandler.Ping)
		router.GET("/metrics", gin.WrapH(promhttp.Handler()))
	}

	log.Printf("Server running on port %s", *port)
	if err := router.Run(":" + *port); err != nil {
		log.Fatal("Server failed to start:", err)
	}
}
