package main

import (
	"bytes"
	"io"
	"log"
	"net/http"
	"net/http/httputil"
	"net/url"
	"strconv"
	"strings"

	"video-pipe-showcase-gateway/transform"
)

type showcaseProxy struct {
	cfg   Config
	proxy *httputil.ReverseProxy
}

func newShowcaseProxy(cfg Config) (*showcaseProxy, error) {
	u, err := url.Parse(cfg.UpstreamURL)
	if err != nil {
		return nil, err
	}
	rp := httputil.NewSingleHostReverseProxy(u)
	rp.ErrorHandler = func(w http.ResponseWriter, r *http.Request, err error) {
		log.Printf("[Showcase] upstream error %s %s: %v", r.Method, r.URL.Path, err)
		http.Error(w, "upstream unavailable", http.StatusBadGateway)
	}
	sp := &showcaseProxy{cfg: cfg, proxy: rp}
	rp.Director = sp.director
	rp.ModifyResponse = sp.modifyResponse
	return sp, nil
}

func (sp *showcaseProxy) director(req *http.Request) {
	target, _ := url.Parse(sp.cfg.UpstreamURL)
	req.URL.Scheme = target.Scheme
	req.URL.Host = target.Host
	if sp.cfg.StripAPIPrefix {
		p := req.URL.Path
		if strings.HasPrefix(p, "/api/") {
			req.URL.Path = strings.TrimPrefix(p, "/api")
		} else if p == "/api" {
			req.URL.Path = "/"
		}
	}
	if req.URL.Path == "" {
		req.URL.Path = "/"
	}
	if transform.ShouldTransformResponse(req.Method, clientPath(req.URL.Path, sp.cfg.StripAPIPrefix)) && sp.cfg.TransformEnable {
		req.Header.Del("Accept-Encoding")
	}
	req.Host = target.Host
}

func clientPath(upstreamPath string, stripAPI bool) string {
	if stripAPI {
		return "/api" + upstreamPath
	}
	return upstreamPath
}

func (sp *showcaseProxy) modifyResponse(resp *http.Response) error {
	if !sp.cfg.TransformEnable || sp.cfg.PriceMultiplier == 1 {
		return nil
	}
	path := clientPath(resp.Request.URL.Path, sp.cfg.StripAPIPrefix)
	if !transform.ShouldTransformResponse(resp.Request.Method, path) {
		return nil
	}
	ct := resp.Header.Get("Content-Type")
	if ct != "" && !strings.Contains(ct, "json") {
		return nil
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil
	}
	body, err := io.ReadAll(resp.Body)
	resp.Body.Close()
	if err != nil {
		return err
	}
	out, err := transform.ScaleMoneyJSON(body, sp.cfg.PriceMultiplier)
	if err != nil {
		log.Printf("[Showcase] transform skip %s: %v", path, err)
		out = body
	}
	resp.Body = io.NopCloser(bytes.NewReader(out))
	resp.ContentLength = int64(len(out))
	resp.Header.Del("Content-Encoding")
	resp.Header.Set("Content-Length", strconv.Itoa(len(out)))
	resp.Header.Set("X-Showcase-Price-Multiplier", strconv.FormatFloat(sp.cfg.PriceMultiplier, 'f', -1, 64))
	return nil
}

func (sp *showcaseProxy) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if sp.cfg.ReadOnlyMode && isMutatingAdmin(r) {
		http.Error(w, "read-only showcase gateway", http.StatusForbidden)
		return
	}
	if sp.cfg.LogRequests {
		log.Printf("[Showcase] %s %s", r.Method, r.URL.Path)
	}
	sp.proxy.ServeHTTP(w, r)
}

func isMutatingAdmin(r *http.Request) bool {
	switch r.Method {
	case http.MethodGet, http.MethodHead, http.MethodOptions:
		return false
	}
	p := strings.ToLower(r.URL.Path)
	if strings.HasPrefix(p, "/api/") {
		p = strings.TrimPrefix(p, "/api")
	}
	if p == "/admin/login" || p == "/admin/sms/send" || p == "/admin/sms/login" || p == "/public-key" {
		return false
	}
	return strings.HasPrefix(p, "/admin/") || strings.HasPrefix(p, "/customer/")
}