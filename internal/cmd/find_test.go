package cmd

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestFindInteractive(t *testing.T) {
	old := isTerminal
	isTerminal = false
	t.Cleanup(func() { isTerminal = old })

	for _, action := range []string{"--restore", "--rm"} {
		t.Run(action, func(t *testing.T) {
			dir := t.TempDir()
			cmd := newFindCmd().cmd
			cmd.SetArgs([]string{action, "-i", "--trash-dir", dir})
			assert.EqualError(t, cmd.Execute(), "--interactive requires a terminal on stdin and stdout")

			cmd = newFindCmd().cmd
			cmd.SetArgs([]string{action, "--interactive", "--force", "--trash-dir", dir})
			assert.ErrorContains(t, cmd.Execute(), "none of the others can be")
		})
	}
}
