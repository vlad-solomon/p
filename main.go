// p: project picker. Prints the chosen directory on stdout; the shell wrapper cds into it.
// If a Claude conversation was picked, its session id follows on a second line.
package main

import (
	"fmt"
	"os"
	"path/filepath"
)

func main() {
	if args := os.Args[1:]; len(args) > 0 {
		switch {
		case args[0] == "init" && len(args) == 2 && (args[1] == "zsh" || args[1] == "bash"):
			fmt.Print(shellInit)
			return
		case args[0] == "-h" || args[0] == "--help" || args[0] == "help":
			fmt.Print(usage)
			return
		case args[0] != "--c" && args[0] != "--cr":
			fmt.Fprint(os.Stderr, usage)
			os.Exit(2)
		}
	}
	base := os.Getenv("P_BASE")
	if base == "" {
		h, _ := os.UserHomeDir()
		base = filepath.Join(h, "Code", "vlad-solomon")
	}
	items := loadProjects(base)
	if len(items) == 0 {
		fmt.Fprintf(os.Stderr, "p: no projects in %s\n", base)
		os.Exit(1)
	}
	t, err := openTerm()
	if err != nil {
		fmt.Fprintln(os.Stderr, "p: no terminal:", err)
		os.Exit(1)
	}
	res := newUI(items).run(t)
	t.close()
	if res == "" {
		os.Exit(130)
	}
	fmt.Println(res)
}
