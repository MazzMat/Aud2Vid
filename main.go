package main

import (
	"embed"
	"encoding/json"
	"io/fs"
	"log"

	"github.com/wailsapp/wails/v2"
	"github.com/wailsapp/wails/v2/pkg/options"
	"github.com/wailsapp/wails/v2/pkg/options/assetserver"
	"github.com/wailsapp/wails/v2/pkg/options/linux"
)

//go:embed frontend/index.html frontend/style.css frontend/app.js frontend/advanced.js
var files embed.FS

// Su Windows e macOS l'icona è nel pacchetto; su Linux va data alla finestra.
//
//go:embed build/appicon.png
var icon []byte

//go:embed wails.json
var project []byte

// version è il numero indicato in wails.json, lo stesso usato per i pacchetti.
func version() string {
	var p struct {
		Info struct {
			ProductVersion string `json:"productVersion"`
		} `json:"info"`
	}
	if err := json.Unmarshal(project, &p); err != nil {
		log.Print(err)
	}
	return p.Info.ProductVersion
}

func main() {
	assets, err := fs.Sub(files, "frontend")
	if err != nil {
		log.Fatal(err)
	}
	app := NewApp()
	err = wails.Run(&options.App{
		Title:            "Aud2Vid",
		Width:            980,
		Height:           800,
		MinWidth:         760,
		MinHeight:        600,
		AssetServer:      &assetserver.Options{Assets: assets, Handler: dataHandler{app.store, app.previews}},
		BackgroundColour: &options.RGBA{R: 244, G: 245, B: 247, A: 255},
		DragAndDrop:      &options.DragAndDrop{EnableFileDrop: true, DisableWebViewDrop: true},
		Menu:             app.menu(),
		Linux:            &linux.Options{Icon: icon, ProgramName: "Aud2Vid"},
		OnStartup:        app.startup,
		OnBeforeClose:    app.beforeClose,
		OnShutdown:       app.shutdown,
		Bind:             []interface{}{app},
	})
	if err != nil {
		log.Fatal(err)
	}
}
