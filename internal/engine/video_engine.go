package engine

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os/exec"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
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

	_ = v.db.UpdateStatus(task.ID, "probing")
	v.emit(map[string]any{
		"id":     task.ID,
		"type":   "video",
		"status": "probing",
	})

	ytAbs, _ := filepath.Abs(v.ytDlpPath)
	ytDir := filepath.Dir(ytAbs)
	absDeno := filepath.Join(ytDir, "..", "deno_bundle", "deno")

	args := []string{
		"--newline", "--progress", "--no-playlist", "--continue", "--ignore-config",
		"--no-cache-dir",
		"--js-runtime", "deno:" + absDeno,
		"--ffmpeg-location", v.ffmpegPath,
		"--merge-output-format", "mp4",
		"--extractor-args", "youtube:player_client=web,android",
		"-o", filepath.Join(task.DestDir, "%(title)s.%(ext)s"),
	}

	if task.Format != "" {
		args = append(args, "-f", fmt.Sprintf("%s+bestaudio/best", task.Format))
	} else {
		args = append(args, "-f", "bestvideo+bestaudio/best")
	}
	args = append(args, task.URL)

	cmd := exec.CommandContext(ctx, ytAbs, args...)
	stdout, _ := cmd.StdoutPipe()
	stderr, _ := cmd.StderrPipe()

	if err := cmd.Start(); err != nil {
		_ = v.db.MarkFailed(task.ID, err.Error())
		return err
	}

	// အခု Error တက်နေတဲ့ parseOutput ပါ
	go v.parseOutput(task.ID, stdout)
	go v.parseOutput(task.ID, stderr)

	if err := cmd.Wait(); err != nil {
		_ = v.db.MarkFailed(task.ID, err.Error())
		return err
	}

	// ✅ COMPLETED EMIT (တိတိကျကျ)
	v.emit(map[string]any{
		"id":         task.ID,
		"type":       "file",
		"status":     "completed",
		"downloaded": int64(100 * 1000),
		"total_size": int64(100 * 1000),
	})

	_ = v.db.UpdateStatus(task.ID, "completed")
	return nil

}

func (v *VideoEngine) parseOutput(id string, r io.Reader) {
	scanner := bufio.NewScanner(r)
	scanner.Buffer(make([]byte, 0, 64*1024), 1024*1024)
	var lastEmit time.Time

	for scanner.Scan() {
		line := scanner.Text()
		var percent float64 = -1
		var speed float64
		var eta string

		if m := rePercent.FindStringSubmatch(line); len(m) == 2 {
			percent, _ = strconv.ParseFloat(m[1], 64)
		}
		if m := reSpeed.FindStringSubmatch(line); len(m) == 3 {
			val, _ := strconv.ParseFloat(m[1], 64)
			unit := strings.ToLower(m[2])
			if strings.Contains(unit, "g") {
				val *= 1024 * 1024 * 1024
			} else if strings.Contains(unit, "m") {
				val *= 1024 * 1024
			} else if strings.Contains(unit, "k") {
				val *= 1024
			}
			speed = val
		}
		if m := reETA.FindStringSubmatch(line); len(m) == 2 {
			eta = m[1]
		}

		if percent >= 0 && time.Since(lastEmit) > 200*time.Millisecond {
			// fake total = 100 for UI
			downloaded := int64(percent * 1000)
			total := int64(100 * 1000)

			v.emit(map[string]any{
				"id":         id,
				"type":       "file",
				"status":     "downloading",
				"downloaded": downloaded,
				"total_size": total,
				"speed":      speed,
				"eta":        eta,
				"file_name":  "Video Download",
			})
			lastEmit = time.Now()

		}
	}
}

func (v *VideoEngine) FetchInfo(url string) (map[string]any, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 35*time.Second)
	defer cancel()

	url = normalizeYouTubeURL(url)
	ytAbs, _ := filepath.Abs(v.ytDlpPath)
	ytDir := filepath.Dir(ytAbs)
	absDeno := filepath.Join(ytDir, "..", "deno_bundle", "deno")

	fmt.Println("🔍 DEBUG PATHS:")
	fmt.Println("YT-DLP:", ytAbs)
	fmt.Println("DENO:", absDeno)

	args := []string{
		"--no-playlist", "--skip-download", "--print-json", "--ignore-config",
		"--js-runtime", "deno:" + absDeno,
		"--extractor-args", "youtube:player_client=web",
		url,
	}

	cmd := exec.CommandContext(ctx, ytAbs, args...)
	var stdout bytes.Buffer
	cmd.Stdout = &stdout
	if err := cmd.Run(); err != nil {
		return nil, err
	}

	var raw map[string]any
	if err := json.Unmarshal(stdout.Bytes(), &raw); err != nil {
		return nil, err
	}
	formatsRaw, _ := raw["formats"].([]any)

	return map[string]any{
		"title":   raw["title"].(string),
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

func normalizeFormats(formats []any) []map[string]any {
	bestByHeight := map[int]map[string]any{}
	for _, f := range formats {
		m, ok := f.(map[string]any)
		if !ok {
			continue
		}
		hVal, _ := m["height"].(float64)
		height := int(hVal)
		if height <= 0 {
			continue
		}
		vcodec, _ := m["vcodec"].(string)
		if vcodec == "none" || vcodec == "" {
			continue
		}

		fid, _ := m["format_id"].(string)
		ext, _ := m["ext"].(string)

		size := toInt64(m["filesize"], m["filesize_approx"])
		if _, found := bestByHeight[height]; !found {

			bestByHeight[height] = map[string]any{
				"height":     height,
				"resolution": fmt.Sprintf("%dp", height),
				"format_id":  fid,
				"ext":        ext,
				"filesize":   size,
			}
		}
	}
	var out []map[string]any
	for _, v := range bestByHeight {
		out = append(out, v)
	}
	sort.Slice(out, func(i, j int) bool { return out[i]["height"].(int) > out[j]["height"].(int) })
	return out
}

func toInt64(v1, v2 any) int64 {
	if n, ok := v1.(float64); ok {
		return int64(n)
	}
	if n, ok := v2.(float64); ok {
		return int64(n)
	}
	return 0
}
