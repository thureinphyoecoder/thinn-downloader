package engine

import (
	"bufio"
	"context"
	"io"
	"net"
	"net/http"
	"os"
	"sync/atomic"
	"time"

	"thinn-downloader/internal/store"
)

const defaultUA = "Mozilla/5.0 (Windows NT 10.0; Win64; x64)"

var fastHTTPClient = &http.Client{
	Transport: &http.Transport{
		Proxy: http.ProxyFromEnvironment,
		DialContext: (&net.Dialer{
			Timeout:   15 * time.Second,
			KeepAlive: 60 * time.Second,
		}).DialContext,
		ForceAttemptHTTP2:     true,
		MaxIdleConns:          200,
		MaxIdleConnsPerHost:   64,  // ← ဒီကောင်ကို 32–128 ထိ တိုးပါ (အရေးကြီးဆုံး)
		MaxConnsPerHost:       100, // ← ဒါကိုပါ ထည့်ပါ (default မှာ ကန့်သတ်ချက်မရှိပေမယ့် လုံခြုံရေးအတွက်)
		IdleConnTimeout:       90 * time.Second,
		TLSHandshakeTimeout:   10 * time.Second,
		ExpectContinueTimeout: 1 * time.Second,
	},
	// Timeout: 0 ထားပါ (ဒေါင်းကြီးတွေအတွက် global timeout မထားတာ ပိုကောင်း)
}

// Stream mode (no range)
func RunStream(ctx context.Context, t *DownloadTask, db *store.DBManager) error {
	req, _ := http.NewRequestWithContext(ctx, "GET", t.URL, nil)
	req.Header.Set("User-Agent", defaultUA)

	resp, err := fastHTTPClient.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	// O_APPEND အစား O_CREATE|O_WRONLY ကို သုံးပြီး Seek နဲ့ တွဲသုံးတာ ပိုသေချာပါတယ်
	f, err := os.OpenFile(t.Dest, os.O_CREATE|os.O_WRONLY, 0644)
	if err != nil {
		return err
	}
	defer f.Close()

	// 💡 HDD Optimization: resume အတွက် ရှိပြီးသားဖိုင်ဆိုဒ်ကို သွားမယ်
	info, _ := f.Stat()
	currentPos := info.Size()
	_, _ = f.Seek(currentPos, 0)
	atomic.StoreInt64(&t.Downloaded, currentPos)

	// 💡 HDD အတွက် bufio.Writer သုံးပေးတာက OS ဆီကို ခဏခဏ Write မခေါ်တော့ဘဲ
	// Batch အလိုက် ရေးပေးလို့ HDD head movement ကို အများကြီး လျှော့ချပေးပါတယ်
	writer := bufio.NewWriterSize(f, 1024*1024) // 1MB Buffer
	defer writer.Flush()

	buf := make([]byte, 256*1024)
	lastUpdate := time.Now()

	for {
		select {
		case <-ctx.Done():
			_ = writer.Flush() // ရပ်ရင် disk ထဲ အကုန်တွန်းထည့်မယ်
			return ctx.Err()
		default:
		}

		n, err := resp.Body.Read(buf)
		if n > 0 {
			_, werr := writer.Write(buf[:n])
			if werr != nil {
				return werr
			}
			atomic.AddInt64(&t.Downloaded, int64(n))
		}

		// ၃ စက္ကန့်တစ်ခါ DB update လုပ်ပြီး progress မှတ်မယ်
		if time.Since(lastUpdate) >= 3*time.Second {
			currentDownloaded := atomic.LoadInt64(&t.Downloaded)
			_ = db.UpdateDownloadProgress(t.ID, currentDownloaded, 0, -1)
			lastUpdate = time.Now()
		}

		if err == io.EOF {
			_ = writer.Flush()
			_ = db.UpdateStatus(t.ID, "completed")
			return nil
		}
		if err != nil {
			return err
		}
	}
}
