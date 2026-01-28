package main

import (
	"context"
	"encoding/json"
	"log"
	"net/http"
	"os"
	"path/filepath"

	"github.com/google/uuid"

	"thinn-downloader/internal/engine"
	"thinn-downloader/internal/store"
)

var (
	db          *store.DBManager
	fileEngine  *engine.Engine
	videoEngine *engine.VideoEngine
)

// --------------------------------
// Helpers
// --------------------------------

func downloadsDir() string {
	home, err := os.UserHomeDir()
	if err != nil {
		return "./downloads"
	}
	return filepath.Join(home, "Downloads")
}

func writeJSON(w http.ResponseWriter, code int, payload any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	_ = json.NewEncoder(w).Encode(payload)
}

// --------------------------------
// Handlers
// --------------------------------

// ---- health check ----
func pingHandler(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, 200, map[string]any{"ok": true})
}

// ---- yt-dlp info ----
func videoInfoHandler(w http.ResponseWriter, r *http.Request) {
	url := r.URL.Query().Get("url")
	if url == "" {
		http.Error(w, "url required", 400)
		return
	}

	info, err := videoEngine.FetchInfo(url)
	if err != nil {
		http.Error(w, err.Error(), 500)
		return
	}

	writeJSON(w, 200, info)
}

// ---- start video download ----
type VideoDownloadReq struct {
	URL    string `json:"url"`
	Format string `json:"format"`
	Title  string `json:"title"`
}

func videoDownloadHandler(w http.ResponseWriter, r *http.Request) {
	var req VideoDownloadReq
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "bad json", 400)
		return
	}

	if req.URL == "" {
		http.Error(w, "url required", 400)
		return
	}

	id := uuid.New().String()

	// register DB
	_ = db.CreateDownload(id, req.Title, req.URL, 0)

	task := &engine.VideoTask{
		ID:      id,
		URL:     req.URL,
		DestDir: downloadsDir(),
		Format:  req.Format,
	}

	go func() {
		log.Println("[DAEMON] video start:", id)
		if err := videoEngine.Start(context.Background(), task); err != nil {
			log.Println("[DAEMON] video error:", err)
		}
	}()

	writeJSON(w, 200, map[string]any{
		"ok": true,
		"id": id,
	})
}

// ---- pause / resume (file only for now) ----
func pauseHandler(w http.ResponseWriter, r *http.Request) {
	id := r.URL.Query().Get("id")
	if id == "" {
		http.Error(w, "id required", 400)
		return
	}
	fileEngine.Pause(id)
	writeJSON(w, 200, map[string]any{"ok": true})
}

func resumeHandler(w http.ResponseWriter, r *http.Request) {
	id := r.URL.Query().Get("id")
	if id == "" {
		http.Error(w, "id required", 400)
		return
	}

	// 1️⃣ DB record ကိုယူ
	rec, err := db.GetDownload(id)
	if err != nil {
		http.Error(w, err.Error(), 404)
		return
	}

	// 2️⃣ DB → Engine task mapping
	task := &engine.DownloadTask{
		ID:         rec.ID,
		URL:        rec.URL,
		FileName:   rec.FileName,
		TotalSize:  rec.TotalSize,
		Downloaded: rec.DownloadedSize,
		Status:     rec.Status,
		Dest:       filepath.Join(downloadsDir(), rec.FileName),
	}

	// 3️⃣ Resume
	go func() {
		if err := fileEngine.Start(context.Background(), task); err != nil {
			log.Println("[DAEMON] resume error:", err)
		}
	}()

	writeJSON(w, 200, map[string]any{"ok": true})
}

// --------------------------------
// Main
// --------------------------------

func main() {
	var err error

	db, err = store.NewDBManager("./downloader.db")
	if err != nil {
		log.Fatal(err)
	}

	fileEngine = engine.NewEngine(db, nil)

	videoEngine = engine.NewVideoEngine(
		db,
		nil,
		"./bin/yt-dlp", // <-- path to yt-dlp
		"./bin/ffmpeg", // <-- path to ffmpeg
	)

	http.HandleFunc("/ping", pingHandler)

	http.HandleFunc("/info", videoInfoHandler)
	http.HandleFunc("/download/video", videoDownloadHandler)

	http.HandleFunc("/pause", pauseHandler)
	http.HandleFunc("/resume", resumeHandler)

	log.Println("[DAEMON] listening on 127.0.0.1:16888")
	log.Fatal(http.ListenAndServe("127.0.0.1:16888", nil))
}
