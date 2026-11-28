package main

import (
	"fmt"
	"os"
	"strconv"
	"strings"
)

type Config struct {
	ListenAddr       string
	UpstreamURL      string
	StripAPIPrefix   bool
	PriceMultiplier  float64
	TransformEnable  bool
	ReadOnlyMode     bool
	LogRequests      bool
}

func LoadConfig() (Config, error) {
	up := strings.TrimSpace(os.Getenv("UPSTREAM_URL"))
	if up == "" {
		up = "http://127.0.0.1:8080"
	}
	up = strings.TrimRight(up, "/")

	mul := 1.0
	if v := strings.TrimSpace(os.Getenv("PRICE_MULTIPLIER")); v != "" {
		f, err := strconv.ParseFloat(v, 64)
		if err != nil || f <= 0 {
			return Config{}, fmt.Errorf("PRICE_MULTIPLIER 无效: %q", v)
		}
		mul = f
	}

	addr := strings.TrimSpace(os.Getenv("LISTEN_ADDR"))
	if addr == "" {
		addr = ":8090"
	}

	return Config{
		ListenAddr:      addr,
		UpstreamURL:     up,
		StripAPIPrefix:  envBool("STRIP_API_PREFIX", true),
		PriceMultiplier: mul,
		TransformEnable: envBool("TRANSFORM_ENABLE", true),
		ReadOnlyMode:    envBool("READ_ONLY_MODE", false),
		LogRequests:     envBool("LOG_REQUESTS", false),
	}, nil
}

func envBool(key string, def bool) bool {
	v := strings.TrimSpace(os.Getenv(key))
	if v == "" {
		return def
	}
	switch strings.ToLower(v) {
	case "1", "true", "yes", "on":
		return true
	case "0", "false", "no", "off":
		return false
	default:
		return def
	}
}