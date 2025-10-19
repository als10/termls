package nav

type Item struct {
	Name  string
	IsDir bool
}
type Model struct {
	PWD      string
	Items    []Item
	Selected int
	Top      int
}

func (m Model) SelectedItem() (Item, bool) {
	if m.Selected < 0 || m.Selected >= len(m.Items) { return Item{}, false }
	return m.Items[m.Selected], true
}

// Pure updates (no I/O)
func MoveUp(m Model) Model {
	if m.Selected > 0 { m.Selected-- }
	return m
}
func MoveDown(m Model) Model {
	if m.Selected < len(m.Items)-1 { m.Selected++ }
	return m
}
func ClampScroll(m Model, viewH int) Model {
	if m.Selected < m.Top { m.Top = m.Selected }
	if m.Selected >= m.Top+viewH { m.Top = m.Selected - viewH + 1 }
	if m.Top < 0 { m.Top = 0 }
	return m
}
