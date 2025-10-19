package app

import (
	"context"
	"errors"
	"time"

	"github.com/als10/files/internal/editor"
	"github.com/als10/files/internal/fs"
	"github.com/als10/files/internal/nav"
	"github.com/als10/files/internal/term"
	"github.com/als10/files/internal/ui"
)

type App struct {
	fs     fs.Repo
	term   term.Terminal
	edit   editor.Opener
	model  nav.Model
	keymap ui.Keymap
}

func New(fs fs.Repo, t term.Terminal, ed editor.Opener) *App {
	return &App{fs: fs, term: t, edit: ed, keymap: ui.DefaultKeymap()}
}

func (a *App) Init() error {
	if err := a.term.EnterRaw(); err != nil { return err }
	if err := a.term.HideCursor(); err != nil { return err }
	pwd, err := a.fs.Pwd(); if err != nil { return err }
	items, err := a.fs.ReadDir("."); if err != nil { return err }

	a.model.PWD = pwd
	for _, e := range items {
		a.model.Items = append(a.model.Items, nav.Item{Name: e.Name, IsDir: e.IsDir})
	}
	return a.draw()
}

func (a *App) draw() error {
	size, _ := a.term.Size()
	viewH := max(1, size.H-3)
	a.model = nav.ClampScroll(a.model, viewH)
	buf := ui.Render(a.model, size) // returns ANSI bytes
	if err := a.term.Clear(); err != nil { return err }
	_, err := a.term.Write(buf)
	return err
}

func (a *App) Run(ctx context.Context) (finalPath string, _ error) {
	defer func() {
		_ = a.term.ShowCursor()
		_ = a.term.ExitRaw()
	}()

	// simple input loop (could be select w/ timers for blink, etc.)
	in := make([]byte, 64)

	for {
		// very basic resize polling (or wire SIGWINCH to send Resize events)
		select {
		case <-time.After(300 * time.Millisecond):
			_ = a.draw()
		default:
		}

		n, err := a.term.ReadInput(in)
		if err != nil {
			if errors.Is(err, context.Canceled) { return "", err }
			return "", err
		}
		events := a.keymap.Map(in[:n]) // parse bytes -> []Event
		changed := false

		for _, ev := range events {
			switch ev.(type) {
			case nav.InputUp:
				a.model = nav.MoveUp(a.model); changed = true
			case nav.InputDown:
				a.model = nav.MoveDown(a.model); changed = true
			case nav.InputEnter:
				if it, ok := a.model.SelectedItem(); ok {
					if it.IsDir {
						_ = a.fs.Chdir(it.Name)      // adapter method (unexported helper)
						// reload dir
						a.reload()
						changed = true
					} else {
						// exit raw, open, return to raw
						_ = a.term.ShowCursor()
						_ = a.term.ExitRaw()
						_ = a.edit.Open(it.Name)
						_ = a.term.EnterRaw()
						_ = a.term.HideCursor()
						changed = true
					}
				}
			case nav.InputQuit:
				p, _ := a.fs.Pwd()
				return p, nil
			case nav.Resize:
				changed = true
			}
		}
		if changed {
			if err := a.draw(); err != nil { return "", err }
		}
	}
}

func (a *App) reload() {
	pwd, _ := a.fs.Pwd()
	ents, _ := a.fs.ReadDir(".")
	a.model.PWD, a.model.Items, a.model.Selected, a.model.Top = pwd, nil, 0, 0
	for _, e := range ents {
		a.model.Items = append(a.model.Items, nav.Item{Name: e.Name, IsDir: e.IsDir})
	}
}

func max(a, b int) int { if a > b { return a }; return b }
