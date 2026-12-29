package common

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestReplace4GetEnv(t *testing.T) {
	home, err := os.UserHomeDir()
	require.NoError(t, err)
	t.Setenv("CDD_TEAM", "my team")
	t.Setenv("HOME_PROJECT", "project")
	t.Setenv("CDD_LITERAL", "$CDD_TEAM")
	for path, want := range map[string]string{
		"${HOME}/$CDD_TEAM":           home + "/my team",
		"~/${CDD_TEAM}/$HOME_PROJECT": home + "/my team/project",
		"$HOME/${CDD_TEAM}-docs":      home + "/my team-docs",
		"/tmp/$CDD_LITERAL":           "/tmp/$CDD_TEAM",
		"/tmp/$5":                     "/tmp/$5",
		"/tmp/$$CDD_TEAM":             "/tmp/$CDD_TEAM",
		"~draft":                      "~draft",
	} {
		got, err := Replace4Get(path)
		require.NoError(t, err)
		assert.Equal(t, want, got, path)
	}
}

func TestReplace4StoreKeepsEnvReferences(t *testing.T) {
	t.Setenv("CDD_ROOT", t.TempDir())
	t.Setenv("CDD_TEAM", "one")
	const path = "${CDD_ROOT}/$CDD_TEAM"
	stored, err := Replace4Store(path)
	require.NoError(t, err)
	require.Equal(t, path, stored)

	t.Setenv("CDD_TEAM", "two")
	got, err := Replace4Get(stored)
	require.NoError(t, err)
	assert.Equal(t, os.Getenv("CDD_ROOT")+"/two", got)
}

func TestReplace4StoreRelativeEnv(t *testing.T) {
	t.Setenv("CDD_TEAM", "my team/app")
	home := func() (string, error) { return "/home/me", nil }
	work := func() (string, error) { return "/home/me/work", nil }
	var checked string
	stored, err := _replace4store("src/$CDD_TEAM/..", home, work, func(path string) error {
		checked = path
		return nil
	})
	require.NoError(t, err)
	assert.Equal(t, filepath.FromSlash("/home/me/work/src/my team"), checked)
	assert.Equal(t, "${HOME}/work/src/$CDD_TEAM/..", stored)
}

func TestMissingEnvDoesNotResolveToRoot(t *testing.T) {
	t.Setenv("CDD_ROOT", "")
	_, err := Replace4Get("${CDD_ROOT}/bin")
	require.ErrorContains(t, err, "CDD_ROOT")
	require.NoError(t, os.Unsetenv("CDD_ROOT"))
	_, err = Replace4Get("$CDD_ROOT/bin")
	require.ErrorContains(t, err, "CDD_ROOT")
	_, err = Replace4Store("$CDD_ROOT/bin")
	require.ErrorContains(t, err, "CDD_ROOT")
}

func Test__replace4store(t *testing.T) {
	hd := func() (string, error) {
		return "/home/my", nil
	}
	wd := func() (string, error) {
		return "/home/my/work", nil
	}
	dummyChF := func(path string) error {
		return nil
	}
	type args struct {
		path string
		hdF  dirFunc
		wdF  dirFunc
		chF  dirCheckFunc
	}
	tests := []struct {
		name    string
		args    args
		want    string
		wantErr bool
	}{
		{
			name: "absolute",
			args: args{
				path: "/var/log/basic",
				hdF:  hd,
				wdF:  wd,
				chF:  dummyChF,
			},
			want:    "/var/log/basic",
			wantErr: false,
		},
		{
			name: "absolute under home",
			args: args{
				path: "/home/my/basic",
				hdF:  hd,
				wdF:  wd,
				chF:  dummyChF,
			},
			want:    "${HOME}/basic",
			wantErr: false,
		},
		{
			name: "rel path",
			args: args{
				path: "basic/ch1",
				hdF:  hd,
				wdF:  wd,
				chF:  dummyChF,
			},
			want:    "${HOME}/work/basic/ch1",
			wantErr: false,
		},
		{
			name: ".",
			args: args{
				path: ".",
				hdF:  hd,
				wdF:  wd,
				chF:  dummyChF,
			},
			want:    "${HOME}/work",
			wantErr: false,
		},
		{
			name: "HOME",
			args: args{
				path: "${HOME}",
				hdF:  hd,
				wdF:  wd,
				chF:  dummyChF,
			},
			want:    "${HOME}",
			wantErr: false,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := _replace4store(tt.args.path, tt.args.hdF, tt.args.wdF, tt.args.chF)
			if (err != nil) != tt.wantErr {
				t.Errorf("_replace4store() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if got != tt.want {
				t.Errorf("_replace4store() got = %v, want %v", got, tt.want)
			}
		})
	}
}
