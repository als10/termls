package term

type Size struct{ W, H int }

type Terminal interface {
	EnterRaw() error
	ExitRaw() error
	Size() (Size, error)
	ReadInput(dst []byte) (int, error)
	Write(p []byte) (int, error)
	Clear() error
	HideCursor() error
	ShowCursor() error
}
