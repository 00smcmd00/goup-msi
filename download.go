//go:build windows

package main

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json/v2"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"time"
)

const sourceURL = "https://go.dev/dl/"

func DownloadAndVerify(f *File) (string, error) {
	url := sourceURL + f.Filename
	destPath := filepath.Join(os.TempDir(), f.Filename)

	resp, err := http.Get(url)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("bad status: %s", resp.Status)
	}

	out, err := os.Create(destPath)
	if err != nil {
		return "", err
	}
	defer out.Close()

	totalSize := resp.ContentLength
	if totalSize <= 0 {
		totalSize = f.Size
	}

	hasher := sha256.New()
	pw := NewProgress(totalSize, time.Now())

	if _, err := io.Copy(io.MultiWriter(out, hasher, pw), resp.Body); err != nil {
		return "", err
	}

	pw.Print()
	fmt.Println()

	if err := out.Close(); err != nil {
		return "", err
	}

	actualHash := hex.EncodeToString(hasher.Sum(nil))
	if actualHash != f.SHA256 {
		_ = os.Remove(destPath)
		return "", fmt.Errorf("SHA256 mismatch: expected %s, got %s", f.SHA256, actualHash)
	}

	return destPath, nil
}

func GetReleases() <-chan []Release {
	relCh := make(chan []Release, 1)

	url := sourceURL + "?mode=json"

	go func() {
		resp, err := http.Get(url)
		if err != nil {
			panic(err)
		}
		defer resp.Body.Close()

		var rel []Release
		if err := json.UnmarshalRead(resp.Body, &rel); err != nil {
			fmt.Printf("JSON decode error: %s", err)
			os.Exit(0)
		}

		relCh <- rel
	}()

	return relCh
}
