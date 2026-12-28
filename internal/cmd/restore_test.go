package cmd

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/umlx5h/gtrash/internal/trash"
)

func TestRestoreTo(t *testing.T) {
	makeFile := func(t *testing.T, original string) trash.File {
		t.Helper()
		dir := t.TempDir()
		f := trash.File{
			OriginalPath:  original,
			TrashPath:     filepath.Join(dir, "file"),
			TrashInfoPath: filepath.Join(dir, "file.trashinfo"),
		}
		require.NoError(t, os.WriteFile(f.TrashPath, []byte("contents"), 0600))
		require.NoError(t, os.WriteFile(f.TrashInfoPath, nil, 0600))
		return f
	}

	t.Run("preserve the original path without an override", func(t *testing.T) {
		f := makeFile(t, filepath.Join(t.TempDir(), "a", "file"))
		require.NoError(t, doRestore([]trash.File{f}, "", false))
		require.FileExists(t, f.OriginalPath)
	})

	t.Run("restore directly into the requested directory", func(t *testing.T) {
		dest := t.TempDir()
		f := makeFile(t, filepath.Join(t.TempDir(), "a", "file"))
		require.NoError(t, doRestore([]trash.File{f}, dest, false))
		data, err := os.ReadFile(filepath.Join(dest, "file"))
		require.NoError(t, err)
		require.Equal(t, "contents", string(data))
	})

	t.Run("reject duplicate destinations before moving files", func(t *testing.T) {
		files := []trash.File{
			makeFile(t, filepath.Join(t.TempDir(), "a", "file")),
			makeFile(t, filepath.Join(t.TempDir(), "b", "file")),
		}
		require.Error(t, doRestore(files, t.TempDir(), false))
		for _, f := range files {
			require.FileExists(t, f.TrashPath)
			require.FileExists(t, f.TrashInfoPath)
		}
	})
}
