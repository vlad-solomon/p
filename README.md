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

### Keys

Type to filter projects. The right side (Claude conversations + Info) shows when the
terminal is at least 100 columns wide.

| Key | Projects (default) | Claude column |
| --- | --- | --- |
| `↑` / `↓` | move selection | move selection |
| `PgUp` / `PgDn` | jump 10 projects | |
| `Enter` | cd into project | cd and resume that conversation |
| `→` | move cursor in the search; at the end of the search, focus the Claude column | |
| `←` | move cursor in the search | back to projects |
| `Esc` | clear the search | back to projects |
| typing / `Backspace` | edit the search | back to projects and edit the search |
| `Ctrl-U` / `Ctrl-W` | delete to start of search / previous word | |
| `Home` / `End` | cursor to start / end of the search | |
| `Ctrl-/` | show / hide the right side | show / hide the right side |
| `Ctrl-C` | quit | quit |

Mouse: click a project or conversation to select it; the scroll wheel scrolls whichever
box the pointer is over (Projects, Claude or Info).
