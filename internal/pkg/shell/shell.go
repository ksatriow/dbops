package shell

import (
	"fmt"
	"os"
	"os/exec"
)

// Run executes a shell command using "bash -c", streaming stdout/stderr.
func Run(cmd string) error {
	c := exec.Command("bash", "-c", cmd)
	c.Stdout = os.Stdout
	c.Stderr = os.Stderr
	return c.Run()
}

// RunInDir executes a shell command in a specific working directory.
func RunInDir(dir, cmd string) error {
	c := exec.Command("bash", "-c", cmd)
	c.Stdout = os.Stdout
	c.Stderr = os.Stderr
	c.Dir = dir
	return c.Run()
}

// Escape performs minimal shell escaping for filesystem paths.
func Escape(path string) string {
	return fmt.Sprintf("'%s'", path)
}


