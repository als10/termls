# termls — a minimal terminal file explorer

termls is a lightweight terminal UI (TUI) written in Go that lets you browse the filesystem easily.
It opens a fullscreen interface listing files and directories, supports keyboard navigation, and can drop you into the directory you select.

## Features

- Lists all files and folders in the current directory
- Highlights the selected entry (reverse video style)
- Navigate with <kbd>↑</kbd>/<kbd>↓</kbd> or <kbd>j</kbd>/<kbd>k</kbd>
- Press <kbd>Enter</kbd> to:
  - open a directory and navigate into it
  - open a file in your $EDITOR (defaults to vim)
- Press <kbd>q</kbd> to quit — the wrapper then cds you into the folder you last visited
- Clean terminal handling: alternate screen, hidden cursor, restored state on exit

## Installation

### Prerequisites

- Go 1.22+
- A POSIX-like shell (bash, zsh, etc.)
- $EDITOR environment variable set (defaults to vim if unset)

### Clone and build
```
git clone https://github.com/als10/termls.git
cd termls
go build -o ./bin/termls
```

That produces a termls binary in the `bin` directory.

## Running locally

The program has two parts:
- The Go binary — the TUI itself
- The wrapper script — captures the path printed by the binary and `cd`s into it

### Directly run the TUI (for testing)
```
./bin/termls
```

You’ll see the interface. Navigate and press q to quit — it’ll print the last visited directory to stderr.

### Install the wrapper script

Copy or symlink it somewhere in your PATH, for example:

```
chmod +x termls
mv termls ~/bin/termls
```

Now run it by sourcing so the directory change affects your shell:
```
source termls
```

> source (or .) is required because a subshell cannot change its parent shell’s working directory.

Alternatively, if you want it to open a new shell in the selected directory, edit the last few lines of the wrapper (see comments inside).

## How it works

The Go TUI prints its live interface to stdout and, when quitting with q, prints the final directory path to stderr.

The wrapper script runs the binary:
- displays stdout normally (so you see the UI)
- captures stderr (the final path) into a temporary file

After the program exits, the wrapper:
- reads the temp file,
- deletes it,
- and cds into that directory.

## Example session
```
$ source termls
.
├── main.go
├── go.mod
├── internal/
└── README.md
↑/↓  navigate, Enter  open, q  quit

# You navigate into internal/ui and quit there
# After quitting:
$ pwd
/home/alston/projects/termls/internal/ui
```
