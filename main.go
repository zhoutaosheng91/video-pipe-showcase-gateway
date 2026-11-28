package main

import (
	"log"
	"net/http"
)

func main() {
	cfg, err := LoadConfig()
	if err != nil {
		log.Fatalf("[Showcase] config: %v", err)
	}
	log.Printf("[Showcase] listen=%s upstream=%s multiplier=%.4f strip_api=%v transform=%v readonly=%v",
		cfg.ListenAddr, cfg.UpstreamURL, cfg.PriceMultiplier, cfg.StripAPIPrefix, cfg.TransformEnable, cfg.ReadOnlyMode)

	p, err := newShowcaseProxy(cfg)
	if err != nil {
		log.Fatalf("[Showcase] proxy: %v", err)
	}

	mux := http.NewServeMux()
	mux.HandleFunc("/health", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"status":"ok","service":"video-pipe-showcase-gateway"}`))
	})
	mux.Handle("/", p)

	log.Fatal(http.ListenAndServe(cfg.ListenAddr, mux))
}