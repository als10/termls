// package main

// import (
// 	"fmt"
// 	"os"
// 	"os/exec"
// 	"os/signal"
// 	"sort"
// 	"syscall"

// 	"golang.org/x/term"
// )

// type Item struct {
// 	Name    string
// 	IsDir   bool
// 	Special bool // true for ".."
// }

// func main() {
// 	// enter raw mode
// 	oldState, err := term.MakeRaw(int(os.Stdin.Fd()))
// 	if err != nil {
// 		fmt.Fprintln(os.Stderr, "failed to set raw mode:", err)
// 		os.Exit(1)
// 	}
// 	defer func() {
// 		resetAttrs()
// 		showCursor()
// 		moveCursor(0, 0)
// 		clearScreen()
// 		_ = term.Restore(int(os.Stdin.Fd()), oldState)
// 		if pwd, err := os.Getwd(); err == nil {
// 			fmt.Print(pwd)
// 		}
// 	}()

// 	// cleanup on SIGINT/TERM
// 	sig := make(chan os.Signal, 1)
// 	signal.Notify(sig, os.Interrupt, syscall.SIGTERM, syscall.SIGQUIT)
// 	go func() {
// 		<-sig
// 		resetAttrs()
// 		showCursor()
// 		moveCursor(0, 0)
// 		clearScreen()
// 		_ = term.Restore(int(os.Stdin.Fd()), oldState)
// 		os.Exit(0)
// 	}()

// 	hideCursor()

// 	items, err := loadItems(".")
// 	if err != nil {
// 		fmt.Fprintln(os.Stderr, "error:", err)
// 		return
// 	}
// 	selected, top := 0, 0

// 	_, h := termSize()
// 	draw(items, selected, top, h)

// 	buf := make([]byte, 64)
// 	for {
// 		n, err := os.Stdin.Read(buf)
// 		if err != nil || n == 0 {
// 			break
// 		}

// 		i := 0
// 		changed := false
// 		needRedraw := false

// 		for i < n {
// 			b := buf[i]

// 			// arrow keys ESC [ A/B
// 			if b == 0x1b && i+2 < n && buf[i+1] == '[' {
// 				switch buf[i+2] {
// 				case 'A': // up
// 					if selected > 0 {
// 						selected--
// 						changed = true
// 					}
// 				case 'B': // down
// 					if selected < len(items)-1 {
// 						selected++
// 						changed = true
// 					}
// 				}
// 				i += 3
// 				continue
// 			}

// 			switch b {
// 			case 'q', 'Q':
// 				return
// 			case 'k':
// 				if selected > 0 {
// 					selected--
// 					changed = true
// 				}
// 			case 'j':
// 				if selected < len(items)-1 {
// 					selected++
// 					changed = true
// 				}
// 			case '\r', '\n': // enter
// 				if len(items) == 0 {
// 					break
// 				}
// 				item := items[selected]
// 				switch {
// 				case item.Special:
// 					_ = os.Chdir("..")
// 					items, _ = loadItems(".")
// 					selected, top = 0, 0
// 					needRedraw = true
// 				case item.IsDir:
// 					_ = os.Chdir(item.Name)
// 					items, _ = loadItems(".")
// 					selected, top = 0, 0
// 					needRedraw = true
// 				default:
// 					// open file in editor and return to TUI
// 					if err := openInEditor(item.Name, oldState); err != nil {
// 						// show error briefly when back
// 						// (we’ll just redraw; error goes to stderr)
// 						fmt.Fprintln(os.Stderr, "editor error:", err)
// 					}
// 					needRedraw = true
// 				}
// 			}

// 			i++
// 		}

// 		if changed || needRedraw {
// 			_, h = termSize()
// 			viewH := max(1, h-3)
// 			if selected < top {
// 				top = selected
// 			} else if selected >= top+viewH {
// 				top = selected - viewH + 1
// 			}
// 			if top < 0 {
// 				top = 0
// 			}
// 			draw(items, selected, top, h)
// 		}
// 	}
// }

// func openInEditor(path string, oldState *term.State) error {
// 	// leave raw mode so editor has a normal tty
// 	_ = term.Restore(int(os.Stdin.Fd()), oldState)
// 	showCursor()
// 	clearScreen()
// 	moveCursor(0, 0)

// 	editor := os.Getenv("VISUAL")
// 	if editor == "" {
// 		editor = os.Getenv("EDITOR")
// 	}
// 	if editor == "" {
// 		editor = "vim"
// 	}

// 	cmd := exec.Command(editor, path)
// 	cmd.Stdin = os.Stdin
// 	cmd.Stdout = os.Stdout
// 	cmd.Stderr = os.Stderr

// 	err := cmd.Run()

// 	// go back to raw mode + redraw-ready screen
// 	newState, rerr := term.MakeRaw(int(os.Stdin.Fd()))
// 	if rerr == nil {
// 		*oldState = *newState // update saved state so defer uses latest
// 	}
// 	hideCursor()
// 	clearScreen()
// 	moveCursor(0, 0)
// 	resetAttrs()
// 	return err
// }

// func loadItems(dir string) ([]Item, error) {
// 	entries, err := os.ReadDir(dir)
// 	if err != nil {
// 		return nil, err
// 	}
// 	// dirs first, then files; both alpha
// 	sort.Slice(entries, func(i, j int) bool {
// 		di, dj := entries[i].IsDir(), entries[j].IsDir()
// 		if di != dj {
// 			return di && !dj
// 		}
// 		return entries[i].Name() < entries[j].Name()
// 	})

// 	items := make([]Item, 0, len(entries)+1)
// 	items = append(items, Item{Name: "..", IsDir: true, Special: true})
// 	for _, e := range entries {
// 		items = append(items, Item{Name: e.Name(), IsDir: e.IsDir()})
// 	}
// 	return items, nil
// }

// func draw(items []Item, selected, top, h int) {
// 	clearScreen()
// 	moveCursor(0, 0)

// 	pwd, _ := os.Getwd()
// 	fmt.Printf("\x1b[1m%s\x1b[0m\n\n", pwd)

// 	viewH := max(1, h-3)
// 	end := min(len(items), top+viewH)

// 	for i := top; i < end; i++ {
// 		name := items[i].Name
// 		if items[i].IsDir && (name == ".." || name[len(name)-1] != '/') {
// 			name += "/"
// 		}
// 		if i == selected {
// 			fmt.Printf("\x1b[7m%s\x1b[0m\n", name)
// 		} else {
// 			fmt.Println(name)
// 		}
// 	}
// 	for i := end; i < top+viewH; i++ {
// 		fmt.Println()
// 	}

// 	fmt.Println("(↑/↓ or j/k to move, Enter to open (dir/file), q to quit)")
// }

// func termSize() (int, int) {
// 	w, h, err := term.GetSize(int(os.Stdout.Fd()))
// 	if err != nil {
// 		return 80, 24
// 	}
// 	return w, h
// }

// func clearScreen()        { fmt.Print("\x1b[2J") }
// func moveCursor(r, c int) { fmt.Printf("\x1b[%d;%dH", r+1, c+1) }
// func hideCursor()         { fmt.Print("\x1b[?25l") }
// func showCursor()         { fmt.Print("\x1b[?25h") }
// func resetAttrs()         { fmt.Print("\x1b[0m") }
// func min(a, b int) int    { if a < b { return a }; return b }
// func max(a, b int) int    { if a > b { return a }; return b }

// cmd/termls/main.go
package main

import (
	"context"
	"fmt"
	"os"

	"github.com/als10/files/internal/app"
	"github.com/als10/files/internal/editor"
	"github.com/als10/files/internal/fs"
	"github.com/als10/files/internal/term"
)

func main() {
	a := app.New(fs.NewOS(), term.NewXTerm(), editor.EnvEditor{})
	if err := a.Init(); err != nil {
		fmt.Fprintln(os.Stderr, "init:", err)
		os.Exit(1)
	}
	final, err := a.Run(context.Background())
	// clean terminal already handled by app; only print final dir if quitting
	if err == nil && final != "" {
		// print to stdout so wrapper script or `cd "$(termls)"` can use it
		fmt.Fprint(os.Stderr, final)
	} else if err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
}
