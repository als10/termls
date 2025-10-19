package ui

import "github.com/als10/files/internal/nav"

type Keymap struct{}

func DefaultKeymap() Keymap { return Keymap{} }

func (Keymap) Map(in []byte) (evs []nav.Event) {
	// simple parser for ESC [ A/B (arrows) + chars
	for i := 0; i < len(in); {
		switch in[i] {
		case 0x1b:
			// ESC [ A/B
			if i+2 < len(in) && in[i+1] == '[' {
				switch in[i+2] {
				case 'A':
					evs = append(evs, nav.InputUp{})
				case 'B':
					evs = append(evs, nav.InputDown{})
				}
				i += 3
				continue
			}
		case 'k':
			evs = append(evs, nav.InputUp{})
		case 'j':
			evs = append(evs, nav.InputDown{})
		case 'q', 'Q':
			evs = append(evs, nav.InputQuit{})
		case '\r', '\n':
			evs = append(evs, nav.InputEnter{})
		}
		i++
	}
	return
}
