package config

import (
    "time"
)

type Config struct {
	Port               string
	Error500Prob       float64 // вероятность 500 (в долях, например 0.01 = 1%)
	Error400Prob       float64 // вероятность 400
	MinResponseTime    time.Duration
	MaxResponseTime  time.Duration
}