package main

import (
	"embed"
	"io/fs"
	"log"
	"net/http"
	"runtime"

	"github.com/wailsapp/wails/v2"
	"github.com/wailsapp/wails/v2/pkg/options"
	"github.com/wailsapp/wails/v2/pkg/options/assetserver"
	"github.com/wailsapp/wails/v2/pkg/options/mac"
	"github.com/wailsapp/wails/v2/pkg/options/windows"
	wailsruntime "github.com/wailsapp/wails/v2/pkg/runtime"
)

const nativeWindows = runtime.GOOS == "windows"

//go:embed frontend/index.html frontend/styles.css frontend/app.js
var frontend embed.FS

func main() {
	assets, err := fs.Sub(frontend, "frontend")
	if err != nil {
		log.Fatal(err)
	}
	app := newApp()
	err = wails.Run(&options.App{
		Title:             "Galunch",
		Width:             1120,
		Height:            760,
		MinWidth:          780,
		MinHeight:         560,
		HideWindowOnClose: !nativeWindows,
		BackgroundColour:  options.NewRGB(14, 15, 23),
		AssetServer:       &assetserver.Options{Assets: assets, Handler: http.HandlerFunc(app.serveArtwork)},
		OnStartup:         app.startup,
		OnBeforeClose:     app.beforeClose,
		OnShutdown:        app.shutdown,
		Bind:              []interface{}{app},
		Mac: &mac.Options{
			TitleBar:   mac.TitleBarHiddenInset(),
			Appearance: mac.NSAppearanceNameDarkAqua,
		},
		Windows: &windows.Options{Theme: windows.Dark},
		SingleInstanceLock: &options.SingleInstanceLock{
			UniqueId: "io.galunch.launcher",
			OnSecondInstanceLaunch: func(options.SecondInstanceData) {
				wailsruntime.WindowShow(app.ctx)
				if nativeWindows && wailsruntime.WindowIsMinimised(app.ctx) {
					wailsruntime.WindowUnminimise(app.ctx)
				}
			},
		},
	})
	if err != nil {
		log.Fatal(err)
	}
}
