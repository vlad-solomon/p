# p

Fuzzy project picker for the terminal. Type `p`, filter, Enter to `cd` into the project.
Press → to move into the Claude column and pick a past conversation to resume it.

## Requirements

- [Go](https://go.dev/dl/) to install
- zsh or bash, on macOS or Linux
- [Claude Code](https://claude.com/claude-code) (`claude`) for the conversation column and `--c` / `--cr`

## Install

1. Install the binary:

   ```sh
   go install github.com/vlad-solomon/p@latest
   ```

   Make sure `$(go env GOPATH)/bin` (usually `~/go/bin`) is on your `PATH`,
   or install somewhere that already is: `GOBIN=~/.local/bin go install github.com/vlad-solomon/p@latest`

2. Add these lines to `~/.zshrc` (or `~/.bashrc`, with `p init bash`), pointing `P_BASE`
   at the folder that holds your projects:

   ```sh
   export P_BASE="$HOME/Code"
   eval "$(p init zsh)"
   ```

3. Open a new terminal (or `source ~/.zshrc`).

The shell line is needed because a program can't change its parent shell's directory;
it defines a small `p` function that runs the picker and `cd`s for you.

## Use

```
p          pick a project and cd into it
p --c      ...then start claude
p --cr     ...then claude --resume
```

Picking a conversation in the Claude column always resumes that conversation.
