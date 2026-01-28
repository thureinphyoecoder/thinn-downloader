package engine

import (
	"context"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"sync"
	"sync/atomic"
	"time"

	"thinn-downloader/internal/store"
)

const (
	maxWorkers            = 64              // အများဆုံး worker ကန့်သတ်ချက် (RAM မစားအောင်)
	bufferSize            = 4 * 1024 * 1024 // 4 mb
	initialWorkers        = 16
	retryLimit            = 3
	connectTimeout        = 30 * time.Second
	responseHeaderTimeout = 15 * time.Second
)

// DownloadTask ...
type DownloadTask struct {
	ID         string
	URL        string
	Dest       string
	FileName   string
	TotalSize  int64
	Downloaded int64
	Status     string
	lastBytes  int64
	lastTime   time.Time
	emit       func(any)
}

func (t *DownloadTask) Emit(v any) {
	if t.emit != nil {
		t.emit(v)
	}
}

// Engine ...
type Engine struct {
	db     *store.DBManager
	emit   func(any)
	scaler *AdaptiveScaler
	mu     sync.Mutex
	tasks  map[string]context.CancelFunc
	ioLock sync.Mutex
}

func NewEngine(db *store.DBManager, onUpdate func(any)) *Engine {
	return &Engine{
		db:     db,
		emit:   onUpdate,
		scaler: NewAdaptiveScaler(4, maxWorkers), // အစက 4 ကနေ စပါ
		tasks:  make(map[string]context.CancelFunc),
	}
}

// Start ...
func (e *Engine) Start(ctx context.Context, task *DownloadTask) error {
	// ၁။ Context နဲ့ Task စီမံခန့်ခွဲမှု
	ctx, cancel := context.WithCancel(ctx)
	e.mu.Lock()
	e.tasks[task.ID] = cancel
	e.mu.Unlock()

	defer func() {
		e.mu.Lock()
		delete(e.tasks, task.ID)
		e.mu.Unlock()
	}()

	task.emit = e.emit

	// ၂။ Folder တည်ဆောက်ခြင်း
	if err := os.MkdirAll(filepath.Dir(task.Dest), 0755); err != nil {
		return e.fail(task, err)
	}

	// 💡 ၃။ Resume အတွက် အရင်ဒေါင်းပြီးသား Chunks ရှိမရှိ စစ်မယ်
	chunks, err := e.db.GetChunks(task.ID)
	if err != nil || len(chunks) == 0 {
		// Chunks မရှိမှ အသစ်ဆောက်မယ်
		if err := e.db.CreateChunksSafe(task.ID, task.TotalSize); err != nil {
			return e.fail(task, err)
		}
		chunks, _ = e.db.GetChunks(task.ID)
	}

	// 💡 ၄။ လက်ရှိ ဒေါင်းပြီးသမျှကို အရင်တွက်ထုတ်မယ် (ဒီနေရာမှာ လုပ်မှ Truncate ကို ရှောင်လို့ရမှာ)
	var downloaded int64
	for _, c := range chunks {
		downloaded += c.Downloaded
	}
	atomic.StoreInt64(&task.Downloaded, downloaded)

	// ၅။ File ကို ဖွင့်ခြင်း
	f, err := os.OpenFile(task.Dest, os.O_CREATE|os.O_RDWR, 0644)
	if err != nil {
		return e.fail(task, err)
	}
	defer f.Close()

	// 💡 ၆။ အရေးကြီးဆုံးအပိုင်း: ဒေါင်းပြီးသား လုံးဝမရှိမှသာ File Size ကို Pre-allocate လုပ်မယ်
	// အကယ်၍ downloaded > 0 ဖြစ်နေရင် (Resume ဆိုရင်) Truncate ကို ကျော်ရမယ်
	if task.TotalSize > 0 && downloaded == 0 {
		_ = f.Truncate(task.TotalSize)
	}

	// ၇။ Streaming စတင်ခြင်း
	return e.startStreaming(ctx, task, chunks, f)
}

// startExtreme ...
func (e *Engine) startStreaming(ctx context.Context, task *DownloadTask, chunks []store.ChunkRecord, f *os.File) error {
	task.Status = "downloading"
	_ = e.db.UpdateStatus(task.ID, "downloading")

	var wg sync.WaitGroup
	// Chunk တွေကို channel ထဲထည့်မယ်
	taskChan := make(chan store.ChunkRecord, len(chunks))

	// Speed Tracking channel
	speedChan := make(chan int64, 1)
	go e.trackSpeed(ctx, task, speedChan)

	// ၁။ Worker နှိုးတဲ့ Helper Function (Scaler က ခေါ်သုံးဖို့)
	spawnWorker := func() {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for {
				select {
				case <-ctx.Done(): // Context ပိတ်ရင် ရပ်မယ်
					return
				case c, ok := <-taskChan:
					if !ok {
						return
					} // Channel ထဲ data မရှိတော့ရင် ရပ်မယ်
					chunk := c
					w := &Worker{
						ctx:    ctx,
						task:   task,
						db:     e.db,
						chunk:  &chunk,
						file:   f,
						ioLock: &e.ioLock,
					}
					_ = w.Run()
				}
			}
		}()
	}

	// ၂။ အစပိုင်းမှာ Initial Workers (၁၆ ခု) နဲ့ စတင်မယ်
	activeWorkers := initialWorkers
	for i := 0; i < activeWorkers; i++ {
		spawnWorker()
	}

	// ၃။ Chunks တွေ channel ထဲ အကုန်ပစ်ထည့်လိုက်မယ်
	for _, c := range chunks {
		if c.EndByte == -1 || c.Downloaded < (c.EndByte-c.StartByte+1) {
			taskChan <- c
		}
	}
	close(taskChan) // Channel ပိတ်လိုက်ပေမယ့် Worker တွေက အထဲကဟာ ကုန်အောင်ဆွဲနေဦးမှာပါ

	// ၄။ Progress & Scaling Monitoring Loop
	ticker := time.NewTicker(1 * time.Second)
	defer ticker.Stop()

	var currentSpeed int64
	for {
		select {
		case <-ctx.Done():
			// Cancel လုပ်ရင် Worker တွေ ပြီးအောင် ခဏစောင့်မယ် (သို့) ချက်ချင်းထွက်မယ်
			go func() { wg.Wait() }()
			return ctx.Err()

		case s := <-speedChan:
			currentSpeed = s

			// 🚀 ၅။ Scaler ဆီက ဆုံးဖြတ်ချက် တောင်းမယ်
			decision, amount := e.scaler.DecideExtreme(currentSpeed, activeWorkers)

			if decision == ScaleUp && activeWorkers < maxWorkers {
				// Speed တက်နိုင်သေးရင် Worker ထပ်တိုးမယ်
				for i := 0; i < amount; i++ {
					if activeWorkers < maxWorkers {
						spawnWorker()
						activeWorkers++
					}
				}
				fmt.Printf("🚀 Scaling UP: %d workers (Speed: %d bytes/s)\n", activeWorkers, currentSpeed)
			} else if decision == ScaleDown && activeWorkers > 4 {
				// Speed ဝုန်းခနဲ ကျသွားရင် (သို့) စက်ဟန်းရင် Worker လျှော့မယ်
				// (မှတ်ချက်- Go မှာ goroutine ကို အတင်းသတ်လို့မရလို့
				// ဒီမှာ activeWorkers count ကိုပဲ လျှော့ပြထားတာပါ၊
				// Worker တွေက task ပြီးရင် သူတို့ဘာသာ exit ဖြစ်သွားပါလိမ့်မယ်)
				activeWorkers -= amount
				fmt.Printf("🐢 Scaling DOWN: %d workers\n", activeWorkers)
			}

		case <-ticker.C:
			// ၆။ Frontend (React) ဆီကို ဒေတာ လွှတ်ပေးမယ်
			e.broadcast(task, currentSpeed)

			// ၇။ ဒေါင်းလုဒ်ပြီးစီးမှု စစ်ဆေးခြင်း
			downloaded := atomic.LoadInt64(&task.Downloaded)
			if task.TotalSize > 0 && downloaded >= task.TotalSize {
				wg.Wait() // Worker အားလုံး အလုပ်ပြီးတဲ့အထိ စောင့်မယ်
				task.Status = "completed"
				_ = e.db.UpdateStatus(task.ID, "completed")
				e.broadcast(task, 0)
				return nil
			}
		}
	}
}

/*
	=========================================================
	  HELPERS

=========================================================
*/
func (e *Engine) resumeInfo(task *DownloadTask) (bool, int64) {
	chunks, err := e.db.GetChunks(task.ID)
	if err != nil {
		return false, 0
	}

	var sum int64
	for _, c := range chunks {
		sum += c.Downloaded
	}

	return sum > 0, sum
}

func (e *Engine) trackSpeed(ctx context.Context, task *DownloadTask, out chan<- int64) {
	t := time.NewTicker(500 * time.Millisecond)
	defer t.Stop()

	task.lastTime = time.Now()
	task.lastBytes = atomic.LoadInt64(&task.Downloaded)

	for {
		select {
		case <-ctx.Done():
			return
		case <-t.C:
			now := time.Now()
			cur := atomic.LoadInt64(&task.Downloaded)
			diff := cur - task.lastBytes
			el := now.Sub(task.lastTime).Seconds()

			speed := int64(0)
			if el > 0 {
				speed = int64(float64(diff) / el)
				if math.IsNaN(float64(speed)) || math.IsInf(float64(speed), 0) {
					speed = 0
				}
			}

			out <- speed

			task.lastBytes = cur
			task.lastTime = now
		}
	}
}

func (e *Engine) broadcast(task *DownloadTask, speed int64) {
	downloaded := atomic.LoadInt64(&task.Downloaded)
	total := task.TotalSize

	progress := 0.0
	if total > 0 {
		progress = float64(downloaded) / float64(total) * 100
		if math.IsNaN(progress) || math.IsInf(progress, 0) {
			progress = 0.0
		}
	}

	task.Emit(map[string]any{
		"event_name": "download:update",
		"url":        task.URL,
		"id":         task.ID,
		"downloaded": downloaded,
		"total_size": total,
		"progress":   progress, // ← NaN မပါအောင် သေချာ ထည့်
		"speed":      speed,
		"status":     task.Status,
		"file_name":  task.FileName,
		"file_path":  task.Dest,
	})
}

func (e *Engine) fail(task *DownloadTask, err error) error {
	task.Status = "failed"
	task.Emit(map[string]any{
		"id":     task.ID,
		"status": "failed",
		"error":  err.Error(),
	})
	return err
}

func (e *Engine) Pause(id string) error {
	e.mu.Lock()
	cancel, ok := e.tasks[id]
	e.mu.Unlock()

	if ok {
		cancel()
		// 💡 အရေးကြီး: Status ကို ချက်ချင်း Update လုပ်ပြီး Broadcast လုပ်ပါ
		_ = e.db.UpdateStatus(id, "paused")

		// UI ဘက်က ခလုတ်ပြောင်းသွားအောင် လွှတ်ပေးရမယ်
		e.broadcast(&DownloadTask{ID: id, Status: "paused"}, 0)
		return nil
	}
	return fmt.Errorf("task not active")
}
