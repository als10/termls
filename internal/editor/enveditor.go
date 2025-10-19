package editor

import (
	"os"
	"os/exec"
)

type EnvEditor struct{}

func (EnvEditor) Open(path string) error {
	ed := os.Getenv("VISUAL")
	if ed == "" { ed = os.Getenv("EDITOR") }
	if ed == "" { ed = "vim" }
	cmd := exec.Command(ed, path)
	cmd.Stdin, cmd.Stdout, cmd.Stderr = os.Stdin, os.Stdout, os.Stderr
	return cmd.Run()
}
