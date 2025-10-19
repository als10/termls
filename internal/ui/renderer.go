package ui

import (
	"strings"

	"github.com/als10/files/internal/nav"
	"github.com/als10/files/internal/term"
)

func Render(m nav.Model, sz term.Size) []byte {
	var b strings.Builder
	// clear + home are done by terminal adapter; we print content only
	WriteBoldStringLn(&b, m.PWD)

	viewH := sz.H - 3
	if viewH < 1 { viewH = 1 }
	end := m.Top + viewH
	if end > len(m.Items) { end = len(m.Items) }

	for i := m.Top; i < end; i++ {
		name := m.Items[i].Name
		if m.Items[i].IsDir && !strings.HasSuffix(name, "/") { name += "/" }
		if i == m.Selected {
			WriteHighlightedStringLn(&b, name)
		} else {
			WriteStringLn(&b, name)
		}
	}
	// pad remaining lines
	for i := end; i < m.Top+viewH; i++ { WriteNewline(&b) }

	WriteStringLn(&b, "(↑/↓ or j/k, Enter open, q quit)")
	return []byte(b.String())
}

func WriteBoldStringLn(b *strings.Builder, s string) {
	b.WriteString("\x1b[1m")
	b.WriteString(s)
	b.WriteString("\x1b[0m")
	WriteNewline(b)
}

func WriteHighlightedStringLn(b *strings.Builder, s string) {
	b.WriteString("\x1b[7m")
	b.WriteString(s)
	b.WriteString("\x1b[0m")
	WriteNewline(b)
}

func WriteStringLn(b *strings.Builder, s string) {
	b.WriteString(s)
	WriteNewline(b)
}

func WriteNewline(b *strings.Builder) {
	b.WriteString("\r\n")
}

