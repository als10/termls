package term

import (
	"fmt"
	"os"

	xterm "golang.org/x/term"
)

type XTerm struct{ old *xterm.State }

func NewXTerm() *XTerm { return &XTerm{} }

func (t *XTerm) EnterRaw() error {
	s, err := xterm.MakeRaw(int(os.Stdin.Fd()))
	if err != nil { return err }
	t.old = s
	fmt.Print("\x1b[?1049h")
	return nil
}
func (t *XTerm) ExitRaw() error {
	if t.old != nil {
		fmt.Print("\x1b[0m\x1b[?25h")
		fmt.Print("\x1b[?1049l") // return to normal screen
		return xterm.Restore(int(os.Stdin.Fd()), t.old)
	}
	return nil
}
func (XTerm) Size() (Size, error) {
	w, h, err := xterm.GetSize(int(os.Stdout.Fd()))
	return Size{W: w, H: h}, err
}
func (XTerm) ReadInput(b []byte) (int, error) { return os.Stdin.Read(b) }
func (XTerm) Write(p []byte) (int, error)     { return os.Stdout.Write(p) }
func (XTerm) Clear() error                    { _, err := fmt.Print("\x1b[2J\x1b[H"); return err }
func (XTerm) HideCursor() error               { _, err := fmt.Print("\x1b[?25l"); return err }
func (XTerm) ShowCursor() error               { _, err := fmt.Print("\x1b[?25h"); return err }
