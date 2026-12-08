package main

// shellInit is the wrapper printed by `p init zsh|bash`. A child process can't
// change its parent shell's directory, so this function runs the picker, cds into
// the chosen project and, if a conversation was picked, resumes it.
// The same body works in zsh and bash.
const shellInit = `p() {
  case "$1" in
    ""|--c|--cr) ;;
    *) command p "$@"; return ;;
  esac
  local out dir sid
  out=$(command p) || return
  dir=${out%%$'\n'*}
  [[ $out == *$'\n'* ]] && sid=${out#*$'\n'}
  [[ -n $dir ]] && cd "$dir" || return
  if [[ -n $sid ]]; then
    claude --resume "$sid"
    return
  fi
  case "$1" in
    --c)  claude ;;
    --cr) claude --resume ;;
  esac
}
`

const usage = `usage:
  p                 pick a project (prints its path; with the shell function, cds into it)
  p --c | --cr      pick, cd, then run claude / claude --resume
  p init zsh|bash   print the shell function; add to your rc file:
                      eval "$(p init zsh)"

env:
  P_BASE            folder to scan for projects (default ~/Code/vlad-solomon)
`
