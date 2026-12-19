//go:build !darwin

package main

import "github.com/wailsapp/wails/v2/pkg/menu"

// Su Windows e Linux non c'è un menu: "Informazioni" si apre dal pulsante.
func (a *App) menu() *menu.Menu { return nil }

func (a *App) updateMenu() {}
