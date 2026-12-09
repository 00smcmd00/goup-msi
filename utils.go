//go:build windows

package main

import (
	"fmt"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
)

func GetCurrentVersion() string {
	out, err := exec.Command("go", "env", "GOVERSION").Output()
	if err == nil {
		v := strings.TrimSpace(string(out))
		if v != "" {
			return v
		}
	}
	return runtime.Version()
}

func FindLatestWindowsInstaller(releases []Release) (*Release, *File, error) {
	for _, rel := range releases {
		if !rel.Stable {
			continue
		}
		for _, f := range rel.Files {
			if f.OS == "windows" && f.Arch == runtime.GOARCH && f.Kind == "installer" {
				return &rel, &f, nil
			}
		}
	}
	return nil, nil, fmt.Errorf("windows/%s installer not found", runtime.GOARCH)
}

func RunInstaller(msiPath string) error {
	absPath, err := filepath.Abs(msiPath)
	if err != nil {
		return err
	}
	cmd := exec.Command("msiexec", "/i", absPath)
	return cmd.Run()
}
