package main

import (
	"context"
	"embed"
	"flag"
	"fmt"
	"os"
	"path/filepath"

	"thinn-downloader/internal/app"

	"github.com/wailsapp/wails/v2"
	"github.com/wailsapp/wails/v2/pkg/options"
	"github.com/wailsapp/wails/v2/pkg/options/assetserver"
	"github.com/wailsapp/wails/v2/pkg/runtime"
)

//go:embed all:frontend/dist
var assets embed.FS

func main() {
	// ၁။ Command-line flags များကို ဖတ်ခြင်း
	// ဥပမာ- thinn-downloader.exe -url "https://..."
	downloadURL := flag.String("url", "", "URL to download (opens in a new window if provided)")
	flag.Parse()

	// ၂။ Instance အသစ်တိုင်းအတွက် App Object ကို အသစ်ဆောက်ပေးရပါမယ် (Global Variable မသုံးရ)
	myApp := app.NewApp()

	// ၃။ Default Window Settings
	width := 1024
	height := 768
	isDialog := false
	title := "THINN Downloader"

	// ၄။ အကယ်၍ URL flag ပါလာပါက Window အသစ် (Dialog mode) အနေနဲ့ ပုံစံပြောင်းမယ်
	if *downloadURL != "" {
		width = 450  // Dialog အတွက် အနံ
		height = 400 // Dialog အတွက် အမြင့်
		isDialog = true
		title = "Downloading: " + filepath.Base(*downloadURL)
	}

	appOptions := &options.App{
		Title:  title,
		Width:  width,
		Height: height,
		// Window ကို screen အလယ်မှာ ပေါ်စေခြင်း
		WindowStartState: options.Normal,
		AssetServer: &assetserver.Options{
			Assets: assets,
		},
		OnStartup: func(ctx context.Context) {
			// Backend app ကို startup လုပ်ခြင်း
			myApp.StartupWithMode(ctx, isDialog)

			// Dialog window ဖြစ်ပါက URL ကို သတ်မှတ်ပြီး Download ချက်ချင်းစတင်ခြင်း
			if isDialog && *downloadURL != "" {
				myApp.SetTargetURL(*downloadURL) // App ထဲမှာ URL ကို သိမ်းထားဖို့

				go func() {
					err := myApp.StartDownloadInCurrentWindow(*downloadURL, ctx)
					if err != nil {
						runtime.EventsEmit(ctx, "download:error", err.Error())
					}
				}()
			}
		},
		Bind: []interface{}{
			myApp,
		},
	}

	// ၅။ Application ကို Run ခြင်း
	err := wails.Run(appOptions)
	if err != nil {
		fmt.Printf("Error starting application: %v\n", err)
		os.Exit(1)
	}
}
