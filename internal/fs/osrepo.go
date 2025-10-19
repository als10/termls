package fs

import (
	"os"
	"sort"
)

type OSRepo struct{}
func NewOS() *OSRepo { return &OSRepo{} }

func (OSRepo) Pwd() (string, error) { return os.Getwd() }
func (OSRepo) Chdir(path string) error { return os.Chdir(path) }
func (OSRepo) ReadDir(path string) ([]Entry, error) {
	ents, err := os.ReadDir(path)
	if err != nil { return nil, err }
	sort.Slice(ents, func(i, j int) bool {
		di, dj := ents[i].IsDir(), ents[j].IsDir()
		if di != dj { return di }
		return ents[i].Name() < ents[j].Name()
	})
	out := make([]Entry, 0, len(ents)+1)
	out = append(out, Entry{Name: "..", IsDir: true})
	for _, e := range ents {
		out = append(out, Entry{Name: e.Name(), IsDir: e.IsDir()})
	}
	return out, nil
}
