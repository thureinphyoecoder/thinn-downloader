package engine

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"

	"thinn-downloader/internal/store"
)

var (
	rePercent = regexp.MustCompile(`(\d+(?:\.\d+)?)%`)
	reSpeed   = regexp.MustCompile(`([\d\.]+)\s*([KMG]?i?)B/s`)
	reETA     = regexp.MustCompile(`ETA\s+([\d:]+)`)
)

type VideoTask struct {
	ID      string
	URL     string
	DestDir string
	Format  string
}

type VideoEngine struct {
	db         *store.DBManager
	emit       func(any)
	ytDlpPath  string
	ffmpegPath string
}

func NewVideoEngine(db *store.DBManager, emit func(any), yt, ff string) *VideoEngine {
	return &VideoEngine{
		db:         db,
		emit:       emit,
		ytDlpPath:  yt,
		ffmpegPath: ff,
	}
}

func (v *VideoEngine) Start(ctx context.Context, task *VideoTask) error {
	if task.URL == "" {
		return errors.New("video url required")
	}

	ytAbs, err := filepath.Abs(v.ytDlpPath)
	if err != nil {
		return err
	}
	ffAbs, err := filepath.Abs(v.ffmpegPath)
	if err != nil {
		return err
	}
	ffDir := filepath.Dir(ffAbs)

	if _, err := os.Stat(ytAbs); err != nil {
		return fmt.Errorf("yt-dlp not found: %s", ytAbs)
	}
	if _, err := os.Stat(ffAbs); err != nil {
		return fmt.Errorf("ffmpeg not found: %s", ffAbs)
	}

	v.emit(map[string]any{
		"event":  "download:update",
		"id":     task.ID,
		"status": "downloading",
	})

	selectedFormat := buildFormat(task.Format)

	args := []string{
		"--newline",
		"--progress",
		"--no-check-certificate",
		"--force-ipv4",
		"-f", selectedFormat,
		"--ffmpeg-location", ffDir,
		"--merge-output-format", "mp4",
		"--user-agent", "Mozilla/5.0",
		"-o", filepath.Join(task.DestDir, "%(title).100s.%(ext)s"),
		task.URL,
	}

	cmd := exec.CommandContext(ctx, ytAbs, args...)

	cmd.Env = append(
		os.Environ(),
		fmt.Sprintf("PATH=%s%c%s", ffDir, os.PathListSeparator, os.Getenv("PATH")),
	)

	stdout, err := cmd.StdoutPipe()
	if err != nil {
		return err
	}
	stderr, err := cmd.StderrPipe()
	if err != nil {
		return err
	}

	if err := cmd.Start(); err != nil {
		return err
	}

	var wg sync.WaitGroup
	wg.Add(2)

	go v.consumeOutput(&wg, task.ID, stdout)
	go v.consumeOutput(&wg, task.ID, stderr)

	// ✅ CRITICAL ORDER
	err = cmd.Wait()
	wg.Wait()

	if err != nil {
		errMsg := fmt.Sprintf("process failed: %v", err)
		v.emit(map[string]any{
			"event":  "download:update",
			"id":     task.ID,
			"status": "failed",
			"error":  errMsg,
		})
		_ = v.db.MarkFailed(task.ID, errMsg)
		return err
	}

	v.emit(map[string]any{
		"event":      "download:update",
		"id":         task.ID,
		"status":     "completed",
		"downloaded": 100,
	})

	_ = v.db.UpdateStatus(task.ID, "completed")
	return nil
}

func (v *VideoEngine) consumeOutput(wg *sync.WaitGroup, id string, r io.Reader) {
	defer wg.Done()

	scanner := bufio.NewScanner(r)
	scanner.Buffer(make([]byte, 64*1024), 2*1024*1024)

	for scanner.Scan() {
		line := scanner.Text()
		v.parseOutputLine(id, line)
	}
}

func buildFormat(userFmt string) string {
	if userFmt == "" {
		return "bestvideo+bestaudio/best"
	}

	re := regexp.MustCompile(`(\d+)p`)
	if m := re.FindStringSubmatch(userFmt); len(m) == 2 {
		h := m[1]
		return fmt.Sprintf(
			"bestvideo[height<=%s]+bestaudio/best[height<=%s]",
			h, h,
		)
	}

	return "bestvideo+bestaudio/best"
}

func (v *VideoEngine) parseOutputLine(id string, line string) {
	update := map[string]any{
		"event":  "download:update",
		"id":     id,
		"status": "downloading",
	}

	found := false

	// Progress percentage
	if m := rePercent.FindStringSubmatch(line); len(m) == 2 {
		if p, err := strconv.ParseFloat(m[1], 64); err == nil {
			update["downloaded"] = int64(p)
			update["total_size"] = int64(100)
			found = true
		}
	}

	// Download speed
	if m := reSpeed.FindStringSubmatch(line); len(m) == 3 {
		speedVal, _ := strconv.ParseFloat(m[1], 64)
		unit := m[2]

		var factor float64 = 1
		switch unit {
		case "K", "Ki":
			factor = 1024
		case "M", "Mi":
			factor = 1024 * 1024
		case "G", "Gi":
			factor = 1024 * 1024 * 1024
		}
		update["speed"] = int64(speedVal * factor)
		found = true
	}

	// ETA
	if m := reETA.FindStringSubmatch(line); len(m) == 2 {
		update["eta"] = m[1]
		found = true
	}

	if found {
		v.emit(update)
	}
}

func (v *VideoEngine) FetchInfo(url string) (map[string]any, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 45*time.Second)
	defer cancel()

	url = normalizeYouTubeURL(url)
	ytAbs, _ := filepath.Abs(v.ytDlpPath)

	args := []string{
		"--dump-json",
		"--no-playlist",
		"--skip-download",
		"--no-check-certificate", // 💡 ဒါလေး ထည့်ပါ
		"--force-ipv4",           // 💡 IPv6 ကြောင့် error တက်တတ်လို့ IPv4 ပဲ သုံးမယ်
		"--user-agent", "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/121.0.0.0 Safari/537.36",
		url,
	}

	cmd := exec.CommandContext(ctx, ytAbs, args...)
	var stdout bytes.Buffer
	var stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr

	if err := cmd.Run(); err != nil {
		fmt.Println("❌ yt-dlp error:", stderr.String())
		return nil, err
	}

	var raw map[string]any
	if err := json.Unmarshal(stdout.Bytes(), &raw); err != nil {
		return nil, err
	}

	formatsRaw, _ := raw["formats"].([]any)
	fmt.Printf("✅ yt-dlp returned %d formats for: %s\n", len(formatsRaw), raw["title"])

	return map[string]any{
		"title":   raw["title"],
		"formats": normalizeFormats(formatsRaw),
	}, nil
}

func normalizeYouTubeURL(u string) string {
	if strings.Contains(u, "/shorts/") {
		parts := strings.Split(u, "/shorts/")
		if len(parts) == 2 {
			return "https://www.youtube.com/watch?v=" + strings.Split(parts[1], "?")[0]
		}
	}
	return u
}

func normalizeFormats(raw []any) []map[string]any {
	var results []map[string]any
	seen := make(map[string]bool)

	fmt.Println("\n=== Processing formats ===")

	for _, f := range raw {
		fmtMap, ok := f.(map[string]any)
		if !ok {
			continue
		}

		height := toInt64(fmtMap["height"], 0)
		vcodec, _ := fmtMap["vcodec"].(string)
		acodec, _ := fmtMap["acodec"].(string)
		formatID := fmt.Sprintf("%v", fmtMap["format_id"])

		// Skip storyboards
		if strings.HasPrefix(formatID, "sb") {
			continue
		}

		if height <= 0 {
			continue
		}

		if vcodec == "none" || vcodec == "" {
			continue
		}

		// Resolution label
		resLabel := ""
		switch {
		case height >= 4320:
			resLabel = "8K (4320p)"
		case height >= 2880:
			resLabel = "5K (2880p)"
		case height >= 2160:
			resLabel = "4K (2160p)"
		case height >= 1440:
			resLabel = "2K (1440p)"
		case height >= 1080:
			resLabel = "1080p (Full HD)"
		case height >= 720:
			resLabel = "720p (HD)"
		case height >= 480:
			resLabel = "480p"
		case height >= 360:
			resLabel = "360p"
		case height >= 240:
			resLabel = "240p"
		case height >= 144:
			resLabel = "144p"
		default:
			resLabel = fmt.Sprintf("%dp", height)
		}

		if seen[resLabel] {
			continue
		}

		fmt.Printf("  ✅ Format %s: %s (vcodec=%s, acodec=%s)\n",
			formatID, resLabel, vcodec, acodec)

		fID := ""
		if id, ok := fmtMap["format_id"].(string); ok {
			fID = id
		} else {
			fID = fmt.Sprintf("%v", fmtMap["format_id"])
		}

		size := toInt64(fmtMap["filesize"], 0)
		if size == 0 {
			size = toInt64(fmtMap["filesize_approx"], 0)
		}

		results = append(results, map[string]any{
			"format_id":  fID,
			"resolution": resLabel,
			"height":     height,
			"ext":        "mp4",
			"filesize":   size,
		})
		seen[resLabel] = true
	}

	sort.Slice(results, func(i, j int) bool {
		return results[i]["height"].(int64) > results[j]["height"].(int64)
	})

	fmt.Printf("\n=== Final: %d unique resolutions ===\n\n", len(results))
	for _, r := range results {
		fmt.Printf("  - %s (format_id=%s)\n", r["resolution"], r["format_id"])
	}

	return results
}

func toInt64(v any, defaultVal int64) int64 {
	if v == nil {
		return defaultVal
	}
	switch i := v.(type) {
	case float64:
		return int64(i)
	case int:
		return int64(i)
	case int64:
		return i
	case string:
		f, err := strconv.ParseFloat(i, 64)
		if err != nil {
			return defaultVal
		}
		return int64(f)
	default:
		return defaultVal
	}
}
