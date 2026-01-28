package engine

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"os"
	"sync"
	"sync/atomic"

	"thinn-downloader/internal/store"
)

// ----------------------------------------------------
// BUFFER POOL (GC pressure လျှော့)
// ----------------------------------------------------
var bufPool = sync.Pool{
	New: func() any {
		return make([]byte, 256*1024) // 256KB read buffer
	},
}

// ----------------------------------------------------
// WORKER
// ----------------------------------------------------
type Worker struct {
	ctx    context.Context
	task   *DownloadTask
	db     *store.DBManager
	chunk  *store.ChunkRecord
	file   *os.File
	ioLock *sync.Mutex // HDD bottleneck ကို ကာကွယ်ရန်
}

// ----------------------------------------------------
// CONSTRUCTOR
// ----------------------------------------------------
func NewWorker(
	ctx context.Context,
	task *DownloadTask,
	db *store.DBManager,
	chunk *store.ChunkRecord, // ❗ 반드시 pointer
	file *os.File,
) *Worker {
	return &Worker{
		ctx:   ctx,
		task:  task,
		db:    db,
		chunk: chunk,
		file:  file,
	}
}

// ----------------------------------------------------
// RUN (CORE DOWNLOAD LOOP)
// ----------------------------------------------------
func (w *Worker) Run() error {
	start := w.chunk.StartByte + w.chunk.Downloaded
	end := w.chunk.EndByte

	req, _ := http.NewRequestWithContext(w.ctx, "GET", w.task.URL, nil)
	if end >= 0 {
		req.Header.Set("Range", fmt.Sprintf("bytes=%d-%d", start, end))
	}
	// Header တွေက အိုကေပါတယ်
	req.Header.Set("User-Agent", "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36")
	req.Header.Set("Connection", "keep-alive")

	resp, err := fastHTTPClient.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode != 200 && resp.StatusCode != 206 {
		return fmt.Errorf("bad status: %d", resp.StatusCode)
	}

	// 💡 Pool ထဲက Buffer ကို သေချာပြန်သုံးမယ်
	buf := bufPool.Get().([]byte)
	defer bufPool.Put(buf)

	offset := start

	for {
		select {
		case <-w.ctx.Done():
			_ = w.db.UpdateChunkProgress(w.chunk.ID, w.chunk.Downloaded)
			return w.ctx.Err()
		default:
		}

		// 💡 ပြင်လိုက်တဲ့နေရာ: tempBuf ကို ဖြုတ်ပြီး buf ကို တိုက်ရိုက်သုံးမယ်
		n, err := resp.Body.Read(buf)
		if n > 0 {
			w.ioLock.Lock()
			// 💡 buf[:n] ကိုပဲ Write လုပ်ရမယ်
			_, werr := w.file.WriteAt(buf[:n], offset)
			w.ioLock.Unlock()

			if werr != nil {
				return werr
			}

			written := int64(n)
			offset += written
			w.chunk.Downloaded += written
			atomic.AddInt64(&w.task.Downloaded, written)

			// 💡 Chunk တိုင်းအတွက် DB ကို ခဏခဏ Update မလုပ်ဘဲ
			// ဒီမှာ Progress ကို Memory ထဲမှာပဲ သိမ်းထားတာ မှန်ပါတယ်
		}

		if err == io.EOF {
			_ = w.db.UpdateChunkProgress(w.chunk.ID, w.chunk.Downloaded)
			return nil
		}
		if err != nil {
			_ = w.db.UpdateChunkProgress(w.chunk.ID, w.chunk.Downloaded)
			return err
		}
	}
}
