package common

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

type dirFunc func() (string, error)
type dirCheckFunc func(string) error

func Replace4Store(path string) (string, error) {
	return _replace4store(
		path,
		func() (string, error) { return os.UserHomeDir() },
		func() (string, error) { return os.Getwd() },
		func(path string) error {
			if !Exists(path) {
				return fmt.Errorf("no dir found for path: [%s]\n", path)
			}
			return nil
		},
	)
}

func _replace4store(path string, hdF, wdF dirFunc, chF dirCheckFunc) (string, error) {
	hd, err := hdF()
	if err != nil {
		return "", err
	}
	wd, err := wdF()
	if err != nil {
		return "", err
	}
	if path == "." {
		return replaceHome(wd, hd), nil
	}
	expanded, err := expandPath(path, hd)
	if err != nil {
		return "", err
	}
	// Resolve variables for the directory check, but keep them in the alias.
	if !filepath.IsAbs(expanded) && !strings.HasPrefix(expanded, "/") {
		if err := chF(filepath.Join(wd, expanded)); err != nil {
			return "", err
		}
		if envRef.MatchString(path) {
			// Joining before expansion could collapse "$DIR/.." too early.
			return strings.TrimSuffix(replaceHome(wd, hd), "/") + "/" + path, nil
		}
		path = filepath.Join(wd, path)
	}
	return replaceHome(path, hd), nil
}

func replaceHome(path, homeDir string) string {
	path, homeDir = filepath.ToSlash(path), filepath.ToSlash(homeDir)
	if path == homeDir || strings.HasPrefix(path, homeDir+"/") {
		return "${HOME}" + strings.TrimPrefix(path, homeDir)
	}
	return path
}

func Replace4Get(path string) (string, error) {
	dir, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	return expandPath(path, dir)
}

// Match named variables and an escaped dollar sign, leaving paths like "$5" alone.
var envRef = regexp.MustCompile(`\$\$|\$\{[^}]+\}|\$[a-zA-Z_][a-zA-Z0-9_]*`)

func expandPath(path, home string) (string, error) {
	if path == "~" || strings.HasPrefix(filepath.ToSlash(path), "~/") {
		path = "${HOME}" + path[1:]
	}
	var err error
	expanded := envRef.ReplaceAllStringFunc(path, func(ref string) string {
		if ref == "$$" {
			return "$"
		}
		name := strings.Trim(ref[1:], "{}")
		if name == "HOME" {
			return home
		}
		value := os.Getenv(name)
		if value == "" && err == nil {
			err = fmt.Errorf("environment variable %s is unset or empty", name)
		}
		return value
	})
	if err != nil {
		return "", err
	}
	return expanded, nil
}
