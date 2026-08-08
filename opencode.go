package main

import (
	"encoding/base64"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httputil"
	"net/url"
	"os"
	"strings"
)

type OCConfig struct {
	Host     string
	Port     int
	Password string
}

var ocConfig OCConfig

func initOpenCode() {
	host := os.Getenv("OPENCODE_HOST")
	if host == "" {
		return
	}

	port := 4096
	if p := os.Getenv("OPENCODE_PORT"); p != "" {
		fmt.Sscanf(p, "%d", &port)
	}

	ocConfig = OCConfig{
		Host:     host,
		Port:     port,
		Password: os.Getenv("OPENCODE_SERVER_PASSWORD"),
	}
}

func handleOCStatus(w http.ResponseWriter, r *http.Request) {
	configured := ocConfig.Host != ""
	result := map[string]interface{}{
		"configured": configured,
		"port":       4096,
	}
	if configured {
		result["host"] = ocConfig.Host
		result["port"] = ocConfig.Port
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(result)
}

func handleOCProxy(w http.ResponseWriter, r *http.Request) {
	if ocConfig.Host == "" {
		http.Error(w, `{"error":"opencode not configured"}`, http.StatusNotFound)
		return
	}

	targetURL := fmt.Sprintf("http://%s:%d", ocConfig.Host, ocConfig.Port)
	target, _ := url.Parse(targetURL)
	proxy := httputil.NewSingleHostReverseProxy(target)

	const prefix = "/api/opencode/proxy/"
	strippedPath := strings.TrimPrefix(r.URL.Path, prefix)
	if !strings.HasPrefix(strippedPath, "/") {
		strippedPath = "/" + strippedPath
	}

	var authHeader string
	if ocConfig.Password != "" {
		authHeader = "Basic " + base64.StdEncoding.EncodeToString([]byte("opencode:"+ocConfig.Password))
	}

	origDirector := proxy.Director
	proxy.Director = func(req *http.Request) {
		origDirector(req)
		req.URL.Path = strippedPath
		req.URL.RawQuery = r.URL.RawQuery
		req.Host = target.Host
		if authHeader != "" {
			req.Header.Set("Authorization", authHeader)
		}
	}

	proxy.ServeHTTP(w, r)
}
