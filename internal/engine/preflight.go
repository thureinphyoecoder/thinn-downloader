package engine

import (
	"context"
	"fmt"
	"net/http"
	"strings"
	"time"
)

type ResourceType int

const (
	ResourceFile ResourceType = iota
	ResourceVideoSite
)

type PreflightResult struct {
	FinalURL      string
	TotalSize     int64
	AcceptRanges  bool
	Type          ResourceType
	PreferStream  bool
	ServerHint    string // debug အတွက်
	SupportsRange bool
}

func Preflight(ctx context.Context, url string) (*PreflightResult, error) {
	client := &http.Client{
		Timeout: 15 * time.Second, // 💡 Timeout မပါရင် အကြာကြီး စောင့်နေရတတ်တယ်
	}

	// 1. HEAD Request စမ်းမယ်
	req, _ := http.NewRequestWithContext(ctx, "HEAD", url, nil)
	req.Header.Set("User-Agent", "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36")

	resp, err := client.Do(req)
	if err == nil {
		defer resp.Body.Close()
		if resp.StatusCode == 200 || resp.StatusCode == 206 {
			return &PreflightResult{
				FinalURL:      resp.Request.URL.String(),
				TotalSize:     resp.ContentLength,
				SupportsRange: resp.Header.Get("Accept-Ranges") == "bytes",
			}, nil
		}
	}

	// 2. HEAD မရရင် (သို့) ContentLength 0 ဖြစ်နေရင် GET bytes=0-0 နဲ့ စမ်းမယ်
	req, _ = http.NewRequestWithContext(ctx, "GET", url, nil)
	req.Header.Set("Range", "bytes=0-0") // 💡 1 byte ပဲ တောင်းကြည့်မယ်
	req.Header.Set("User-Agent", "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36")

	resp, err = client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode == 200 || resp.StatusCode == 206 {
		totalSize := resp.ContentLength

		// 💡 Range တောင်းထားရင် Content-Range: bytes 0-0/524288 ဆိုပြီး လာလိမ့်မယ်
		// အဲ့ဒီ 524288 (Total) ကို ယူရမှာပါ။
		contentRange := resp.Header.Get("Content-Range")
		if contentRange != "" {
			// bytes 0-0/12345 ထဲက 12345 ကို ရှာမယ်
			parts := strings.Split(contentRange, "/")
			if len(parts) > 1 {
				fmt.Sscanf(parts[1], "%d", &totalSize)
			}
		}

		return &PreflightResult{
			FinalURL:      resp.Request.URL.String(),
			TotalSize:     totalSize,
			SupportsRange: resp.Header.Get("Accept-Ranges") == "bytes" || resp.StatusCode == 206,
		}, nil
	}

	return nil, fmt.Errorf("preflight failed with status: %d", resp.StatusCode)
}
