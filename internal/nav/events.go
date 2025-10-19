package nav

type Event interface{ isEvent() }

type (
	InputUp struct{}      // ↑ or 'k'
	InputDown struct{}    // ↓ or 'j'
	InputEnter struct{}   // open dir/file
	InputQuit struct{}    // 'q'
	Resize struct{}       // terminal resized
)

func (InputUp) isEvent()    {}
func (InputDown) isEvent()  {}
func (InputEnter) isEvent() {}
func (InputQuit) isEvent()  {}
func (Resize) isEvent()     {}
