package app

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"time"

	"thinn-downloader/internal/engine"
	"thinn-downloader/internal/proxy"
	"thinn-downloader/internal/store"

	"github.com/google/uuid"
	wailsRuntime "github.com/wailsapp/wails/v2/pkg/runtime"
)

var (
	ytDlpPath  string
	ffmpegPath string
)

func init() {
	cwd, err := os.Getwd()
	if err != nil {
		cwd = "."
	}

	if runtime.GOOS == "windows" {
		ytDlpPath = filepath.Join(cwd, "bin", "windows", "yt-dlp.exe")
		ffmpegPath = filepath.Join(cwd, "bin", "windows", "ffmpeg.exe")
	} else {
		ytDlpPath = filepath.Join(cwd, "bin", "linux", "yt_dlp_bundle", "yt-dlp_linux")
		ffmpegPath = filepath.Join(cwd, "bin", "linux", "ffmpeg-static", "ffmpeg")
	}
}

// ====================
// Types
// ====================
type DownloadReq struct {
	URL      string `json:"url"`
	Filename string `json:"filename"`
	Format   string `json:"format"`
}

type DownloadEvent struct {
	ID         string `json:"id"`
	Type       string `json:"type"` // file | video
	Status     string `json:"status"`
	FileName   string `json:"file_name"`
	FilePath   string `json:"file_path"` // 🔴 ABSOLUTE PATH
	Downloaded int64  `json:"downloaded"`
	TotalSize  int64  `json:"total_size"`
	Speed      int64  `json:"speed"`
}

type App struct {
	ctx          context.Context
	db           *store.DBManager
	engine       *engine.Engine
	videoEngine  *engine.VideoEngine
	targetURL    string
	downloads    map[string]context.CancelFunc
	mu           sync.Mutex
	downloadRoot string
	uiMu         sync.Mutex
}

// ====================
// Initialization
// ====================
func (a *App) emit(event string, payload any) {
	a.uiMu.Lock()
	defer a.uiMu.Unlock()

	if a.ctx == nil {
		return
	}

	wailsRuntime.EventsEmit(a.ctx, event, payload)
}

func NewApp() *App {
	db, err := store.NewDBManager("./downloader.db")
	if err != nil {
		panic(fmt.Sprintf("failed to init DB: %v", err))
	}

	a := &App{
		db:        db,
		downloads: make(map[string]context.CancelFunc),
	}

	a.downloadRoot = a.computeDownloadRoot()
	a.ensureFolders()

	a.engine = engine.NewEngine(db, func(payload any) {
		a.emit("download:update", payload)
	})

	a.videoEngine = engine.NewVideoEngine(
		db,
		func(payload any) {
			if a.ctx != nil {
				a.emit("download:update", payload)
			}
		},
		ytDlpPath,
		ffmpegPath,
	)

	return a
}

func (a *App) computeDownloadRoot() string {
	home, err := os.UserHomeDir()
	if err != nil {
		return filepath.Join(".", "Downloads", "THINN")
	}
	return filepath.Join(home, "Downloads", "THINN")
}

func (a *App) ensureFolders() {
	dirs := []string{"videos", "audios", "files", "others"}
	for _, d := range dirs {
		path := filepath.Join(a.downloadRoot, d)
		if err := os.MkdirAll(path, 0755); err != nil {
			wailsRuntime.LogErrorf(a.ctx, "Failed to create folder %s: %v", path, err)
		}
	}
}

// ====================
// Startup & Target URL
// ====================
func (a *App) StartupWithMode(ctx context.Context, isDialog bool) {
	a.ctx = ctx
	a.setupEventListeners()

	if !isDialog {
		go proxy.StartSniffer(ctx, a)
		go a.startInternalServer()

		// 💡 Window ပွင့်လာတာနဲ့ ရပ်နေတဲ့ download တွေကို အော်တို ပြန်နှိုးမယ်
		go a.resumeActiveDownloads()
	}
}

func (a *App) OpenDownloadDialog(url string) {
	a.openDialogWithFormat(url, "best")
}

func (a *App) openDialogWithFormat(rawURL string, _ string) {
	// လက်ရှိ process (executable) ရဲ့ path ကို ယူပါ
	exe, _ := os.Executable()

	// Command line ကနေ window အသစ်ကို လှမ်းဖွင့်ခိုင်းခြင်း
	// ဒါဆိုရင် main.go က flag.Parse() နဲ့ မိပြီး window သေးသေးလေး ပွင့်လာပါလိမ့်မယ်
	cmd := exec.Command(exe, "-url", rawURL)

	err := cmd.Start()
	if err != nil {
		wailsRuntime.LogErrorf(a.ctx, "Failed to open new window: %v", err)
	}
}

// app.go ထဲမှာ ထည့်ပါ
func (a *App) GetWindowMode() map[string]any {
	// URL flag ပါရင် ဒါက Dialog window ဖြစ်တယ်
	isDialog := a.targetURL != ""
	return map[string]any{
		"isDialog": isDialog,
		"url":      a.targetURL,
	}
}

func (a *App) SetTargetURL(url string) {
	a.mu.Lock()
	defer a.mu.Unlock()
	a.targetURL = url
}

func (a *App) GetTargetURL() string {
	a.mu.Lock()
	defer a.mu.Unlock()
	return a.targetURL
}

// ====================
// Event Listeners
// ====================
func (a *App) setupEventListeners() {
	wailsRuntime.EventsOn(a.ctx, "dialog:start", func(optionalData ...any) {
		if len(optionalData) == 0 {
			return
		}
		data, ok := optionalData[0].(map[string]any)
		if !ok {
			return
		}

		urlStr, _ := data["url"].(string)
		format, _ := data["format"].(string)

		if urlStr == "" {
			return
		}

		if format != "" {
			_, err := a.startVideoDownload(urlStr, format)
			if err != nil {
				wailsRuntime.LogErrorf(a.ctx, "dialog:start video download failed: %v", err)
				a.emit("download:error", map[string]any{"error": err.Error()})
			} else {
				a.emit("refresh_download_list", nil)
			}
		} else {
			_, err := a.StartNewDownload(urlStr)
			if err != nil {
				wailsRuntime.LogErrorf(a.ctx, "dialog:start file download failed: %v", err)
			}
		}
	})

	wailsRuntime.EventsOn(a.ctx, "dialog:pause", func(optionalData ...any) {
		if len(optionalData) == 0 {
			return
		}
		data, ok := optionalData[0].(map[string]any)
		if !ok {
			return
		}
		if id, ok := data["id"].(string); ok && id != "" {
			_ = a.PauseDownload(id)
		}
	})

	wailsRuntime.EventsOn(a.ctx, "dialog:resume", func(optionalData ...any) {
		if len(optionalData) == 0 {
			return
		}
		data, ok := optionalData[0].(map[string]any)
		if !ok {
			return
		}
		if id, ok := data["id"].(string); ok && id != "" {
			_ = a.ResumeDownload(id)
		}
	})

}

// ====================
// Public APIs
// ====================
func probeFile(raw string) (finalURL string, size int64, err error) {
	client := &http.Client{
		CheckRedirect: func(req *http.Request, via []*http.Request) error {
			return nil
		},
		Timeout: 15 * time.Second,
	}

	req, err := http.NewRequest("HEAD", raw, nil)
	if err != nil {
		return raw, -1, err
	}

	resp, err := client.Do(req)
	if err != nil {
		return raw, -1, err
	}
	defer resp.Body.Close()

	return resp.Request.URL.String(), resp.ContentLength, nil
}

func (a *App) StartNewDownload(rawURL string) (string, error) {
	fmt.Printf("🎯 StartNewDownload called with URL: %s\n", rawURL)

	// 💡 Check if it's a video URL
	cleanURL := a.getCleanURL(rawURL)
	isVideo := a.isVideoSite(cleanURL) ||
		strings.Contains(strings.ToLower(cleanURL), "youtube.com") ||
		strings.Contains(strings.ToLower(cleanURL), "youtu.be")

	if isVideo {
		fmt.Printf("🎬 Detected video URL, using video engine\n")
		// Use video engine with best quality
		return a.startVideoDownload(cleanURL, "bestvideo[ext=mp4]+bestaudio[ext=m4a]/best")
	}

	// Regular file download logic...
	fmt.Printf("📄 Detected file URL, using regular download\n")

	existing, _ := a.db.GetDownloadByURL(rawURL)
	if existing != nil && existing.Status == "completed" {
		return existing.ID, nil
	}

	id := uuid.New().String()
	res, err := engine.Preflight(a.ctx, rawURL)
	if err != nil {
		return "", err
	}

	finalURL := res.FinalURL
	size := res.TotalSize
	dest := a.resolveDownloadPath(finalURL)
	fileName := filepath.Base(dest)

	if stat, err := os.Stat(dest); err == nil && stat.Size() == size {
		_ = a.db.CreateDownload(id, fileName, finalURL, size)
		_ = a.db.UpdateStatus(id, "completed")
		a.emit("download:update", map[string]any{
			"id":         id,
			"url":        rawURL,
			"status":     "completed",
			"file_name":  fileName,
			"file_path":  dest,
			"downloaded": size,
			"total_size": size,
			"speed":      0,
			"created_at": time.Now().Format("2006-01-02 15:04:05"),
		})
		return id, nil
	}

	if err := a.db.CreateDownload(id, fileName, finalURL, size); err != nil {
		return "", err
	}

	go func() {
		ctx, cancel := context.WithCancel(a.ctx)
		a.mu.Lock()
		a.downloads[id] = cancel
		a.mu.Unlock()

		defer func() {
			a.mu.Lock()
			delete(a.downloads, id)
			a.mu.Unlock()
		}()

		task := &engine.DownloadTask{
			ID:        id,
			URL:       finalURL,
			Dest:      dest,
			FileName:  fileName,
			TotalSize: size,
		}

		if err := a.engine.Start(ctx, task); err != nil {
			a.emit("download:update", map[string]any{
				"id":     id,
				"status": "failed",
				"error":  err.Error(),
			})
		}
	}()

	return id, nil
}

// app.go မှာ ဒီ function အသစ်ကို ပေါင်းထည့်ပါ
func (a *App) resumeActiveDownloads() {
	records, err := a.db.GetAllDownloads()
	if err != nil {
		return
	}

	for _, rec := range records {
		// 💡 Status က downloading ဖြစ်နေပြီး Engine ထဲမှာ မရှိသေးရင် ပြန်နှိုးမယ်
		if rec.Status == "downloading" {
			go func(r store.DownloadRecord) {
				folder := classify(r.URL)
				dest := filepath.Join(a.downloadRoot, folder, r.FileName)

				ctx, cancel := context.WithCancel(a.ctx)
				a.mu.Lock()
				a.downloads[r.ID] = cancel
				a.mu.Unlock()

				task := &engine.DownloadTask{
					ID: r.ID, URL: r.URL, Dest: dest,
					FileName: r.FileName, TotalSize: r.TotalSize,
				}

				_ = a.engine.Start(ctx, task)
			}(rec)
		}
	}
}

func (a *App) createAndStartWithID(id, url, dest string) (string, error) {
	fileName := filepath.Base(dest)

	if err := a.db.CreateDownload(id, fileName, url, 0); err != nil {
		return "", fmt.Errorf("db create failed: %w", err)
	}

	if err := a.db.DeleteChunks(id); err != nil {
		wailsRuntime.LogWarningf(a.ctx, "DeleteChunks failed (non-critical): %v", err)
	}

	ctx, cancel := context.WithCancel(context.Background())
	a.mu.Lock()
	a.downloads[id] = cancel
	a.mu.Unlock()

	task := &engine.DownloadTask{
		ID:       id,
		URL:      url,
		Dest:     dest,
		FileName: fileName,
		Status:   "starting",
	}

	go func() {
		defer func() {
			a.mu.Lock()
			delete(a.downloads, id)
			a.mu.Unlock()
		}()

		if err := a.engine.Start(ctx, task); err != nil {
			wailsRuntime.LogErrorf(ctx, "engine start failed for %s: %v", id, err)
			a.emit("download:error", map[string]any{
				"id":    id,
				"error": err.Error(),
			})
		}
	}()

	a.emit("refresh_download_list", nil)
	return id, nil
}

// ====================
// Video Download
// ====================
func (a *App) startVideoDownload(url string, format string) (string, error) {
	id := uuid.New().String()

	if format == "" || format == "best" {
		format = "bestvideo+bestaudio/best"
	}

	task := &engine.VideoTask{
		ID:      id,
		URL:     url,
		DestDir: filepath.Join(a.downloadRoot, "videos"),
		Format:  format,
	}

	if err := a.db.CreateDownload(id, "Processing Video...", url, 0); err != nil {
		wailsRuntime.LogErrorf(a.ctx, "startVideoDownload: DB create failed: %v", err)
		return "", err
	}

	go func() {
		if err := a.videoEngine.Start(context.Background(), task); err != nil {
			wailsRuntime.LogErrorf(a.ctx, "startVideoDownload: video engine failed for %s: %v", id, err)
			a.emit("download:error", map[string]any{
				"id":    id,
				"error": err.Error(),
			})
		}
	}()

	a.emit("refresh_download_list", nil)
	wailsRuntime.LogInfof(a.ctx, "[VideoDownload] Started: %s (ID: %s)", url, id)
	return id, nil
}

// ====================
// Proxy Required Methods
// ====================
func (a *App) DownloadVideo(url string) error {
	_, err := a.startVideoDownload(url, "best")
	if err != nil {
		wailsRuntime.LogErrorf(a.ctx, "DownloadVideo failed: %v", err)
		return err
	}
	return nil
}

// 1. လိုအပ်တဲ့ method တစ်ခု (interface မှာ ရှိတဲ့ အတိုင်း)
func (a *App) HandleExternalDownload(url string, filename string, format string) {
	cleanURL := a.getCleanURL(url)

	// filename ကို အခုအချိန်မှာ မသုံးသေးရင်တောင် parameter ထားရမယ်
	_ = filename // မသုံးရင် _ နဲ့ လွှတ်ထားလို့ ရတယ်

	if strings.Contains(strings.ToLower(cleanURL), "youtube.com") ||
		strings.Contains(strings.ToLower(cleanURL), "youtu.be") ||
		strings.Contains(strings.ToLower(cleanURL), "tiktok.com") ||
		a.isVideoSite(cleanURL) {

		if format == "" {
			format = "best"
		}
		a.openDialogWithFormat(cleanURL, format) // dialog ဖွင့်တာ
	} else {
		// သာမန် file ဆို တိုက်ရိုက် download
		_, _ = a.StartNewDownload(cleanURL)
	}

	a.emit("refresh_download_list", nil)
}

func (a *App) StartDownloadInCurrentWindow(url string, ctx context.Context) error {
	if ctx == nil {
		ctx = a.ctx
	}
	_, err := a.StartNewDownload(url)
	return err
}

// app.go ထဲက GetDownloads ကို ဒီလိုပြင်ပါ
func (a *App) GetDownloads() ([]map[string]interface{}, error) {
	downloads, err := a.db.GetAllDownloads()
	if err != nil {
		return nil, err
	}

	result := make([]map[string]interface{}, len(downloads))
	for i, d := range downloads {
		// 💡 URL အလိုက် folder ခွဲတာကို သုံးပြီး Path အပြည့်အစုံ ဆောက်မယ်
		folder := classify(d.URL)
		fullPath := filepath.Join(a.downloadRoot, folder, d.FileName)

		result[i] = map[string]interface{}{
			"id":         d.ID,
			"url":        d.URL,
			"file_name":  d.FileName,
			"status":     d.Status,
			"downloaded": d.DownloadedSize,
			"total_size": d.TotalSize,
			"created_at": d.CreatedAt,
			// 💡 ဒီ path ကို PropertiesWindow က သုံးမှာပါ
			"file_path": fullPath,
		}
	}
	return result, nil
}

// app.go ထဲမှာ ထည့်ပါ (exported method ဖြစ်ရမယ် → D ကြီးနဲ့ စ)
func (a *App) DeleteDownload(id string) error {
	// 1. Cancel ongoing download if running
	a.mu.Lock()
	if cancel, exists := a.downloads[id]; exists {
		cancel()
		delete(a.downloads, id)
	}
	a.mu.Unlock()

	// 2. Delete from DB
	if err := a.db.DeleteDownload(id); err != nil {
		wailsRuntime.LogErrorf(a.ctx, "DeleteDownload: DB delete failed for %s: %v", id, err)
		return err
	}

	// 3. Optional: Delete physical file if needed
	// rec, _ := a.db.GetDownload(id)  // လိုအပ်ရင် file path ယူပြီး os.Remove()
	// ...

	// 4. Notify frontend to refresh list
	a.emit("refresh_download_list", nil)
	wailsRuntime.LogInfof(a.ctx, "[Delete] Download deleted: %s", id)

	return nil
}

// ====================
// Pause / Resume / Dialog
// ====================

func (a *App) PauseDownload(id string) error {
	a.mu.Lock()
	cancel, exists := a.downloads[id]
	a.mu.Unlock()

	if exists {
		cancel() // ဒါက Engine ထဲက Start ကို ရပ်သွားစေမယ် (flushToDisk logic ကို trigger လုပ်မယ်)
		return nil
	}
	return a.db.UpdateStatus(id, "paused")
}

func (a *App) ResumeDownload(id string) error {
	rec, err := a.db.GetDownload(id)
	if err != nil {
		wailsRuntime.LogErrorf(a.ctx, "ResumeDownload: cannot get record %s: %v", id, err)
		return fmt.Errorf("cannot get download record: %w", err)
	}

	if rec.Status != "paused" {
		wailsRuntime.LogInfof(a.ctx, "ResumeDownload: %s is not paused, skipping", id)
		return nil
	}

	folder := classify(rec.URL)
	dest := filepath.Join(a.downloadRoot, folder, rec.FileName)

	ctx, cancel := context.WithCancel(context.Background())
	a.mu.Lock()
	if oldCancel, exists := a.downloads[id]; exists {
		oldCancel()
	}
	a.downloads[id] = cancel
	a.mu.Unlock()

	task := &engine.DownloadTask{
		ID:         rec.ID,
		URL:        rec.URL,
		Dest:       dest,
		TotalSize:  rec.TotalSize,
		Downloaded: rec.DownloadedSize,
		FileName:   rec.FileName,
		Status:     "downloading",
	}

	go func() {
		defer func() {
			a.mu.Lock()
			delete(a.downloads, id)
			a.mu.Unlock()
		}()

		if err := a.engine.Start(ctx, task); err != nil {
			wailsRuntime.LogErrorf(a.ctx, "ResumeDownload: engine start failed for %s: %v", id, err)
			a.emit("download:error", map[string]any{
				"id":    id,
				"error": err.Error(),
			})
		}
	}()

	a.emit("refresh_download_list", nil)
	wailsRuntime.LogInfof(a.ctx, "[Resume] Download resumed: %s", id)
	return nil
}

// ====================
// Helpers
// ====================
func (a *App) isVideoSite(u string) bool {
	lower := strings.ToLower(u)
	videoHosts := []string{
		"tiktok.com", "instagram.com", "facebook.com/watch", "twitter.com", "x.com",
		"vimeo.com", "dailymotion.com",
	}
	for _, host := range videoHosts {
		if strings.Contains(lower, host) {
			return true
		}
	}
	return false
}

func (a *App) resolveDownloadPath(url string) string {
	folder := classify(url)
	name := sanitize(url)
	return filepath.Join(a.downloadRoot, folder, name)
}

func classify(url string) string {
	u := strings.ToLower(url)
	ext := filepath.Ext(u)

	switch ext {
	case ".mp4", ".mkv", ".webm", ".avi", ".mov":
		return "videos"
	case ".mp3", ".wav", ".flac", ".aac", ".ogg":
		return "audios"
	case ".zip", ".rar", ".7z", ".tar", ".gz", ".exe", ".msi", ".deb", ".rpm":
		return "files"
	case ".iso", ".img", ".bin":
		return "files" // ISO ကို files ထဲ ထည့်ပါ
	}

	// URL ထဲမှာ ရှိတဲ့ keyword တွေ စစ်ပါ
	if strings.Contains(u, "youtube.com") || strings.Contains(u, "youtu.be") || strings.Contains(u, "tiktok.com") {
		return "videos"
	}

	return "others"
}

func sanitize(url string) string {
	name := filepath.Base(url)
	if i := strings.Index(name, "?"); i != -1 {
		name = name[:i]
	}
	if name == "" || name == "." || name == "/" {
		name = uuid.New().String()[:8] + ".download"
	}
	return name
}

func (a *App) ensureUniquePath(path string) string {
	extension := filepath.Ext(path)
	nameWithoutExt := strings.TrimSuffix(path, extension)
	newPath := path
	counter := 1
	for {
		if _, err := os.Stat(newPath); os.IsNotExist(err) {
			break
		}
		newPath = fmt.Sprintf("%s (%d)%s", nameWithoutExt, counter, extension)
		counter++
	}
	return newPath
}

func (a *App) getCleanURL(urlStr string) string {
	u, err := url.Parse(urlStr)
	if err != nil {
		return urlStr
	}
	if strings.Contains(u.Host, "youtube.com") {
		v := u.Query().Get("v")
		if v != "" {
			return "https://www.youtube.com/watch?v=" + v
		}
	}
	return urlStr
}

func (a *App) OpenFileLocation(fullPath string) error {
	var cmd *exec.Cmd
	dir := filepath.Dir(fullPath)
	switch runtime.GOOS {
	case "windows":
		cmd = exec.Command("explorer", dir)
	case "darwin":
		cmd = exec.Command("open", dir)
	default:
		cmd = exec.Command("xdg-open", dir)
	}
	return cmd.Run()
}

// ====================
// Proxy & Internal Server
// ====================
func (a *App) startInternalServer() {
	mux := http.NewServeMux()

	cors := func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Access-Control-Allow-Origin", "*")
			w.Header().Set("Access-Control-Allow-Methods", "POST, GET, OPTIONS")
			w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
			if r.Method == "OPTIONS" {
				w.WriteHeader(http.StatusOK)
				return
			}
			next.ServeHTTP(w, r)
		})
	}

	mux.HandleFunc("/info", func(w http.ResponseWriter, r *http.Request) {
		raw := r.URL.Query().Get("url")
		clean := a.getCleanURL(raw)
		info, err := a.videoEngine.FetchInfo(clean)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(info)
	})

	mux.HandleFunc("/download", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			w.WriteHeader(http.StatusMethodNotAllowed)
			return
		}
		var req struct {
			URL    string `json:"url"`
			Format string `json:"format"`
			Title  string `json:"title"`
		}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			http.Error(w, "Invalid request", http.StatusBadRequest)
			return
		}
		a.openDialogWithFormat(req.URL, req.Format)
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{"status":"dialog_opened"}`))
	})

	go func() {
		addr := "127.0.0.1:16888"
		wailsRuntime.LogInfof(a.ctx, "[InternalServer] Listening on http://%s", addr)
		if err := http.ListenAndServe(addr, cors(mux)); err != nil {
			wailsRuntime.LogErrorf(a.ctx, "Internal server failed: %v", err)
		}
	}()
}
