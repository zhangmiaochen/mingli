package main

import (
	"embed"
	"log/slog"
	"os"
	"path/filepath"
	"strings"

	"github.com/wailsapp/wails/v3/pkg/application"
)

// The production frontend bundle is embedded into the executable. Wails serves
// it from memory through AssetFileServerFS; no HTTP listener or port is opened.
//
//go:embed all:frontend/dist
var assets embed.FS

// webviewUserDataPath keeps WebView2's cache/cookies under the app's own
// per-user directory instead of an executable-named folder in %APPDATA%.
// MINGLI_DESKTOP_WEBVIEW_DIR overrides it for isolated local verification.
func webviewUserDataPath() string {
	if override := strings.TrimSpace(os.Getenv("MINGLI_DESKTOP_WEBVIEW_DIR")); override != "" {
		return override
	}
	configDir, err := os.UserConfigDir()
	if err != nil {
		// Empty means Wails falls back to its own default location.
		return ""
	}
	return filepath.Join(configDir, "mingli-platform", "webview2")
}

func main() {
	service := NewPlatformService()
	if err := service.prepare(); err != nil {
		// Do not exit: the window still opens and the Vue UI shows the degraded
		// "service unavailable" state with a retry button. Only the error text
		// is logged; diagnostic notes are never written to logs.
		slog.Error("本地数据库启动检查失败，界面将显示连接失败状态", "error", err)
	}

	app := application.New(application.Options{
		Name:        "综合命理与占星平台",
		Description: "综合命理与占星平台 R1 本地工作台：加密本地档案、离线历法快照、本地数据包校验与离线验证；非正式命理业务，R2 起才交付业务排盘。",
		Services: []application.Service{
			application.NewService(service),
		},
		Assets: application.AssetOptions{
			Handler: application.AssetFileServerFS(assets),
		},
		Windows: application.WindowsOptions{
			WebviewUserDataPath:   webviewUserDataPath(),
			AdditionalBrowserArgs: windowE2EAdditionalBrowserArgs(),
		},
		Mac: application.MacOptions{
			ApplicationShouldTerminateAfterLastWindowClosed: true,
		},
		OnShutdown: func() {
			service.shutdown()
		},
	})

	app.Window.NewWithOptions(application.WebviewWindowOptions{
		Title:  "综合命理与占星平台",
		Width:  1280,
		Height: 820,
		// The layout responds down to 980x680 (see frontend/src/styles.css).
		MinWidth:  980,
		MinHeight: 680,
		// Warm rice-paper background matches the UI, avoiding a white flash
		// before WebView2 paints the first frame.
		BackgroundColour: application.NewRGB(244, 239, 230),
		URL:              "/",
	})

	if err := app.Run(); err != nil {
		service.shutdown()
		slog.Error("桌面应用异常退出", "error", err)
		os.Exit(1)
	}
}
