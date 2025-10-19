package fs

type Entry struct {
	Name  string
	IsDir bool
}

type Repo interface {
	Pwd() (string, error)
	Chdir(path string) error
	ReadDir(path string) ([]Entry, error)
}
