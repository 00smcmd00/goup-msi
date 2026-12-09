//go:build windows

package main

import (
	"fmt"
	"os"
	"strings"
)

func main() {
	releasesCh := GetReleases()
	version := GetCurrentVersion()

	fmt.Printf("Current version: %s\n\n", version)

	releases := <-releasesCh
	latest, installerFile, err := FindLatestWindowsInstaller(releases)
	if err != nil {
		fmt.Println("Error:", err)
		return
	}

	if latest.Version != version {
		fmt.Println("Available new stable version ->", latest.Version)
		fmt.Println()

		var input string
		fmt.Print("y – update\nn/Enter – exit\n> ")
		fmt.Scanln(&input)

		if strings.ToLower(strings.TrimSpace(input)) == "y" {
			msiPath, err := DownloadAndVerify(installerFile)
			if err != nil {
				fmt.Println("\nDownload error:", err)
				return
			}
			defer os.Remove(msiPath)

			fmt.Println("SHA256 verified!\nLaunching installer...")
			if err := RunInstaller(msiPath); err != nil {
				fmt.Println("Installer error:", err)
				return
			}

			fmt.Println("Update finished successfully!")
		}
	} else {
		fmt.Println("Go version is actual!")
	}
}
