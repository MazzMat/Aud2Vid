package main

/*
#cgo CFLAGS: -x objective-c
#cgo LDFLAGS: -framework Cocoa
#import <Cocoa/Cocoa.h>

static void hideOthers(void) { dispatch_async(dispatch_get_main_queue(), ^{ [NSApp hideOtherApplications:nil]; }); }
static void showAll(void) { dispatch_async(dispatch_get_main_queue(), ^{ [NSApp unhideAllApplications:nil]; }); }
*/
import "C"

import (
	"aud2vid/internal/i18n"

	"github.com/wailsapp/wails/v2/pkg/menu"
	"github.com/wailsapp/wails/v2/pkg/menu/keys"
	"github.com/wailsapp/wails/v2/pkg/runtime"
)

// menu ricrea il menu standard dell'app: quello di Wails può mostrare solo un
// avviso senza link, qui "Informazioni" apre la finestra dell'interfaccia.
func (a *App) menu() *menu.Menu {
	m := menu.NewMenu()
	app := m.AddSubmenu("Aud2Vid")
	app.AddText(i18n.T("Informazioni su Aud2Vid", "About Aud2Vid"), nil, func(*menu.CallbackData) {
		runtime.WindowUnminimise(a.ctx)
		runtime.EventsEmit(a.ctx, "about")
	})
	app.AddSeparator()
	app.AddText(i18n.T("Nascondi Aud2Vid", "Hide Aud2Vid"), keys.CmdOrCtrl("h"), func(*menu.CallbackData) { runtime.Hide(a.ctx) })
	app.AddText(i18n.T("Nascondi altre", "Hide Others"), keys.Combo("h", keys.CmdOrCtrlKey, keys.OptionOrAltKey), func(*menu.CallbackData) { C.hideOthers() })
	app.AddText(i18n.T("Mostra tutte", "Show All"), nil, func(*menu.CallbackData) { C.showAll() })
	app.AddSeparator()
	app.AddText(i18n.T("Esci da Aud2Vid", "Quit Aud2Vid"), keys.CmdOrCtrl("q"), func(*menu.CallbackData) { runtime.Quit(a.ctx) })
	m.Append(menu.EditMenu())
	m.Append(menu.WindowMenu())
	return m
}

// updateMenu riscrive le voci nella lingua corrente.
func (a *App) updateMenu() {
	runtime.MenuSetApplicationMenu(a.ctx, a.menu())
	runtime.MenuUpdateApplicationMenu(a.ctx)
}
