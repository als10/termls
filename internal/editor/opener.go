package editor

type Opener interface {
	Open(path string) error
}
