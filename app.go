package main

import (
	"context"

	"github.com/wailsapp/wails/v2/pkg/runtime"
)

// App struct
type App struct {
	ctx context.Context
}

// NewApp creates a new App application struct
func NewApp() *App {
	return &App{}
}

// startup is called when the app starts. The context is saved
// so we can call the runtime methods
func (a *App) startup(ctx context.Context) {
	a.ctx = ctx
}

// Greet returns a greeting for the given name (placeholder, removed later)
func (a *App) Greet(name string) string {
	return "Hello " + name + "!"
}

// OpenFileDialog opens a native file-open dialog, returns chosen path or empty string
func (a *App) OpenFileDialog(title string, filters string) string {
	f, err := runtime.OpenFileDialog(a.ctx, runtime.OpenDialogOptions{
		Title: title,
	})
	if err != nil {
		return ""
	}
	return f
}

// SaveFileDialog opens a native file-save dialog, returns chosen path or empty string
func (a *App) SaveFileDialog(title string) string {
	f, err := runtime.SaveFileDialog(a.ctx, runtime.SaveDialogOptions{
		Title: title,
	})
	if err != nil {
		return ""
	}
	return f
}

// MessageDialog shows a native message box
func (a *App) MessageDialog(messageType string, title string, message string) string {
	var t runtime.MessageDialogType
	switch messageType {
	case "info":
		t = runtime.MessageDialogTypeInformation
	case "warning":
		t = runtime.MessageDialogTypeWarning
	case "error":
		t = runtime.MessageDialogTypeError
	default:
		t = runtime.MessageDialogTypeInfo
	}
	_, err := runtime.MessageDialog(a.ctx, runtime.MessageDialogOptions{
		Type:          t,
		Title:         title,
		Message:       message,
	})
	if err != nil {
		return ""
	}
	return "ok"
}
