package main

import (
	"net/http"
	"os"
	"strings"
)

// Global Configuration
type AppConfig struct {
	Pass   string
	UserId string
	Token  string
}

// Default config instance
var Config = AppConfig{
	Pass:   "", // Add your default password here if needed
	UserId: "",
	Token:  "",
}

func handler(w http.ResponseWriter, r *http.Request) {
	urlPath := r.URL.Path

	// Check password authentication if configured
	if Config.Pass != "" {
		parts := strings.Split(strings.TrimPrefix(urlPath, "/"), "/")
		if len(parts) > 0 && parts[0] == Config.Pass {
			urlPath = "/" + strings.Join(parts[1:], "/")
		} else {
			http.Error(w, "Unauthorized", http.StatusUnauthorized)
			return
		}
	}

	// 1. Static interfaces and routes
	switch urlPath {
	case "/", "/interface.txt":
		sendInterface(w, "files/interface.txt", r)
		return

	case "/txt":
		sendInterface(w, "files/interfaceTXT.txt", r)
		return

	case "/playback.xml":
		sendFile(w, "files/playback.xml", "text/xml;charset=UTF-8")
		return

	case "/m3u8":
		proxyPlaylist(w, r)
		return

	case "/segment":
		proxySegment(w, r)
		return
	}

	// 2. Playback and live stream routing
	if len(urlPath) > 1 {
		pid := strings.TrimPrefix(urlPath, "/")

		// Extract last section if format is /userId/token/PID
		if parts := strings.Split(pid, "/"); len(parts) > 1 {
			pid = parts[len(parts)-1]
		}

		// Sanitize PID from trailing query marks
		if idx := strings.IndexAny(pid, "?&"); idx != -1 {
			pid = pid[:idx]
		}

		// Get playback time parameters case-insensitively
		query := r.URL.Query()
		playbackBegin := getQueryParam(query, "playbackbegin", "playbackBegin", "starttime", "playseek")
		playbackEnd := getQueryParam(query, "playbackend", "playbackEnd", "endtime")

		streamURL, err := GetAndroidURL(pid, 3, playbackBegin, playbackEnd)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}

		// Perform 302 Redirect
		w.Header().Set("Content-Type", "application/json;charset=UTF-8")
		w.Header().Set("Location", streamURL)
		w.WriteHeader(http.StatusFound)
		return
	}

	http.NotFound(w, r)
}

// Case-insensitive query parameter getter
func getQueryParam(query map[string][]string, keys ...string) string {
	for qKey, qValues := range query {
		for _, key := range keys {
			if strings.EqualFold(qKey, key) && len(qValues) > 0 {
				return qValues[0]
			}
		}
	}
	return ""
}

func sendInterface(w http.ResponseWriter, file string, r *http.Request) {
	data, err := os.ReadFile(file)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	txt := strings.ReplaceAll(string(data), "${replace}", "http://"+r.Host)

	w.Header().Set("Content-Type", "text/plain;charset=UTF-8")
	w.Write([]byte(txt))
}

func sendFile(w http.ResponseWriter, file string, contentType string) {
	data, err := os.ReadFile(file)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", contentType)
	w.Write(data)
}