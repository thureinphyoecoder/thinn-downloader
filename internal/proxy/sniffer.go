package proxy

import (
	"context"
	"encoding/json"
	"log"
	"net/http"
	"strings"
)

type AppInterface interface {
	StartNewDownload(url string) (string, error)
	HandleExternalDownload(url string, filename string, format string)
	OpenDownloadDialog(url string)
	DownloadVideo(url string) error
}

func StartSniffer(ctx context.Context, app AppInterface) error {
	mux := http.NewServeMux()

	mux.HandleFunc("/add-url", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "POST, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type")

		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusOK)
			return
		}

		if r.Method != http.MethodPost {
			w.WriteHeader(http.StatusMethodNotAllowed)
			return
		}

		var payload struct {
			URL      string `json:"url"`
			Filename string `json:"filename"`
		}

		if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
			w.WriteHeader(http.StatusBadRequest)
			return
		}

		if payload.URL == "" {
			w.WriteHeader(http.StatusBadRequest)
			return
		}

		u := strings.ToLower(payload.URL)
		log.Println("[SNIFFER] URL:", payload.URL)

		// 🎥 Video
		if strings.Contains(u, "youtube.com") ||
			strings.Contains(u, "youtu.be") ||
			strings.Contains(u, "tiktok.com") {

			go app.OpenDownloadDialog(payload.URL)

		} else {
			// 📦 FILE → START DOWNLOAD IMMEDIATELY
			go app.StartNewDownload(payload.URL)
		}

		_ = json.NewEncoder(w).Encode(map[string]bool{"ok": true})
	})

	server := &http.Server{
		Addr:    "127.0.0.1:8888",
		Handler: mux,
	}

	go func() {
		<-ctx.Done()
		server.Shutdown(context.Background())
	}()

	log.Println("[SNIFFER] listening on 127.0.0.1:8888")
	return server.ListenAndServe()
}
