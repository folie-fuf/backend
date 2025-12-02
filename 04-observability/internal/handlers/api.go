package handlers

import (
    "github.com/gin-gonic/gin"

    "log"
    "time"
    "net/http"
    "math/rand"

    "api/internal/config"
)

type ApiHandler struct {
    cfg config.Config
}

func NewApiHandler(cfg config.Config) *ApiHandler {
    return &ApiHandler{cfg: cfg}
}

func (h *ApiHandler) Ping(c *gin.Context) {
    status_code := decideStatusCode(h.cfg)
    response_time := getRandomResponseTime(h.cfg)

    time.Sleep(response_time)

    log.Printf(`{"timestamp": "%s", "level": "INFO", "service": "ping", "message": "test", "status_code": "%d", "response_time": "%d"}`,
        time.Now().Format(time.RFC3339),
        status_code,
        response_time,
    )
    c.Status(status_code)
}

func getRandomResponseTime(cfg config.Config) time.Duration {
	return cfg.MinResponseTime + time.Duration(rand.Int63n(int64(cfg.MaxResponseTime-cfg.MinResponseTime+1)))
}

func decideStatusCode(cfg config.Config) int {
	randVal := rand.Float64() // [0.0, 1.0)

	if randVal < cfg.Error500Prob {
		return http.StatusInternalServerError // 500
	}
	if randVal < cfg.Error500Prob+cfg.Error400Prob {
		return http.StatusBadRequest // 400
	}
	return http.StatusOK // 200
}

