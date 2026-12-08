# p

Fuzzy project picker for the terminal. Type `p`, filter, Enter to `cd` into the project.
Press → to move into the Claude column and pick a past conversation to resume it.

## Requirements

- [Go](https://go.dev/dl/) to install
- zsh or bash, on macOS or Linux
- [Claude Code](https://claude.com/claude-code) (`claude`) for the conversation column and `--c` / `--cr`

## Install

```sh
go install github.com/vlad-solomon/p@latest
echo 'eval "$(p init zsh)"' >> ~/.zshrc    # or: eval "$(p init bash)" in ~/.bashrc
```

Make sure `$(go env GOPATH)/bin` (usually `~/go/bin`) is on your `PATH`,
or install somewhere that already is: `GOBIN=~/.local/bin go install .`

The shell line is needed because a program can't change its parent shell's directory;
it defines a small `p` function that runs the picker and `cd`s for you.

## Use

```
p          pick a project and cd into it
p --c      ...then start claude
p --cr     ...then claude --resume
```

Picking a conversation in the Claude column always resumes that conversation.

Projects are read from `$P_BASE` (default `~/Code/vlad-solomon`).
