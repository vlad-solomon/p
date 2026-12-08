// p: project picker. Prints the chosen directory on stdout; the shell wrapper cds into it.
package main

import (
	"fmt"
	"os"
	"path/filepath"
)

func main() {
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
