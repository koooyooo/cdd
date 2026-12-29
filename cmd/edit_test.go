package cmd

import (
	"path/filepath"
	"testing"

	"github.com/koooyooo/cdd/common/constant"
	"github.com/stretchr/testify/require"
)

func TestEditCommand(t *testing.T) {
	home := filepath.Join(t.TempDir(), "Test User 日本語")
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)
	path := filepath.Join(home, constant.CDDFilePath)

	for _, tc := range []struct {
		goos   string
		editor string
	}{
		{"windows", "notepad.exe"},
		{"darwin", "vim"},
		{"linux", "vim"},
		{"freebsd", "vim"},
	} {
		t.Run(tc.goos, func(t *testing.T) {
			cmd, err := editCommand(tc.goos)
			require.NoError(t, err)
			require.Equal(t, []string{tc.editor, path}, cmd.Args)
		})
	}
}

func TestEditCommandUnsupportedOS(t *testing.T) {
	cmd, err := editCommand("unknown")
	require.EqualError(t, err, "unsupported os: unknown")
	require.Nil(t, cmd)
}
