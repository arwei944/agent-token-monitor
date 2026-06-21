package main

import (
	"io"
	"mime"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"
)

const tvChartingCDN = "https://charting-library.tradingview-widget.com/charting_library/"
const tvDatafeedsCDN = "https://charting-library.tradingview-widget.com/datafeeds/"

func init() {
	_ = mime.AddExtensionType(".js", "application/javascript")
	_ = mime.AddExtensionType(".mjs", "application/javascript")
	_ = mime.AddExtensionType(".css", "text/css")
	_ = mime.AddExtensionType(".map", "application/json")
	_ = mime.AddExtensionType(".svg", "image/svg+xml")
	_ = mime.AddExtensionType(".woff2", "font/woff2")
}

var chartingHTTPClient = &http.Client{Timeout: 120 * time.Second}

// chartingLibraryHandler: serve local files when present; otherwise proxy TV CDN (full webpack bundles).
func chartingLibraryHandler(staticDir string) http.HandlerFunc {
	libRoot := filepath.Join(staticDir, "charting_library")
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet && r.Method != http.MethodHead {
			http.Error(w, "GET only", http.StatusMethodNotAllowed)
			return
		}
		rel := strings.TrimPrefix(r.URL.Path, "/charting_library/")
		if rel == "" || strings.Contains(rel, "..") {
			http.NotFound(w, r)
			return
		}
		localPath := filepath.Join(libRoot, filepath.FromSlash(rel))
		if fi, err := os.Stat(localPath); err == nil && !fi.IsDir() {
			serveFileWithMIME(w, r, localPath)
			return
		}
		proxyChartingCDN(w, r, rel)
	}
}

func serveFileWithMIME(w http.ResponseWriter, r *http.Request, path string) {
	setMIMEByExt(w, filepath.Ext(path))
	http.ServeFile(w, r, path)
}

func setMIMEByExt(w http.ResponseWriter, ext string) {
	ext = strings.ToLower(ext)
	switch ext {
	case ".js", ".mjs":
		w.Header().Set("Content-Type", "application/javascript; charset=utf-8")
	case ".css":
		w.Header().Set("Content-Type", "text/css; charset=utf-8")
	case ".json", ".map":
		w.Header().Set("Content-Type", "application/json; charset=utf-8")
	case ".svg":
		w.Header().Set("Content-Type", "image/svg+xml")
	default:
		if ct := mime.TypeByExtension(ext); ct != "" {
			w.Header().Set("Content-Type", ct)
		}
	}
}

func proxyChartingCDN(w http.ResponseWriter, r *http.Request, rel string) {
	upstream := tvChartingCDN + rel
	if r.URL.RawQuery != "" {
		upstream += "?" + r.URL.RawQuery
	}
	req, err := http.NewRequestWithContext(r.Context(), http.MethodGet, upstream, nil)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadGateway)
		return
	}
	req.Header.Set("User-Agent", "AgentTokenMonitor/1.0")
	resp, err := chartingHTTPClient.Do(req)
	if err != nil {
		http.Error(w, "charting CDN: "+err.Error(), http.StatusBadGateway)
		return
	}
	defer resp.Body.Close()
	if resp.StatusCode == http.StatusNotFound {
		http.NotFound(w, r)
		return
	}
	if resp.StatusCode >= 400 {
		http.Error(w, "charting CDN status "+resp.Status, resp.StatusCode)
		return
	}
	for k, vv := range resp.Header {
		if strings.EqualFold(k, "Content-Length") || strings.EqualFold(k, "Transfer-Encoding") {
			continue
		}
		for _, v := range vv {
			w.Header().Add(k, v)
		}
	}
	if w.Header().Get("Content-Type") == "" || strings.HasSuffix(strings.ToLower(rel), ".js") {
		setMIMEByExt(w, filepath.Ext(rel))
	}
	w.WriteHeader(resp.StatusCode)
	if r.Method == http.MethodHead {
		return
	}
	_, _ = io.Copy(w, resp.Body)
}

// datafeedsHandler serves local datafeeds when present; otherwise proxies TV CDN (version-matched UDF bundle).
func datafeedsHandler(staticDir string) http.HandlerFunc {
	root := filepath.Join(staticDir, "datafeeds")
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet && r.Method != http.MethodHead {
			http.Error(w, "GET only", http.StatusMethodNotAllowed)
			return
		}
		rel := strings.TrimPrefix(r.URL.Path, "/datafeeds/")
		if rel == "" || strings.Contains(rel, "..") {
			http.NotFound(w, r)
			return
		}
		localPath := filepath.Join(root, filepath.FromSlash(rel))
		if fi, err := os.Stat(localPath); err == nil && !fi.IsDir() {
			serveFileWithMIME(w, r, localPath)
			return
		}
		proxyDatafeedsCDN(w, r, rel)
	}
}

func proxyDatafeedsCDN(w http.ResponseWriter, r *http.Request, rel string) {
	upstream := tvDatafeedsCDN + rel
	if r.URL.RawQuery != "" {
		upstream += "?" + r.URL.RawQuery
	}
	req, err := http.NewRequestWithContext(r.Context(), http.MethodGet, upstream, nil)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadGateway)
		return
	}
	req.Header.Set("User-Agent", "AgentTokenMonitor/1.0")
	resp, err := chartingHTTPClient.Do(req)
	if err != nil {
		http.Error(w, "datafeeds CDN: "+err.Error(), http.StatusBadGateway)
		return
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 400 {
		http.Error(w, "datafeeds CDN status "+resp.Status, resp.StatusCode)
		return
	}
	for k, vv := range resp.Header {
		if strings.EqualFold(k, "Content-Length") || strings.EqualFold(k, "Transfer-Encoding") {
			continue
		}
		for _, v := range vv {
			w.Header().Add(k, v)
		}
	}
	if w.Header().Get("Content-Type") == "" || strings.HasSuffix(strings.ToLower(rel), ".js") {
		setMIMEByExt(w, filepath.Ext(rel))
	}
	w.WriteHeader(resp.StatusCode)
	if r.Method == http.MethodHead {
		return
	}
	_, _ = io.Copy(w, resp.Body)
}