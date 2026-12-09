//go:build windows

package main

import (
	"fmt"
	"strings"
	"time"
)

const (
	barWidth = 40
	megabyte = 1024 * 1024
)

type Progress struct {
	total      int64
	start      time.Time
	downloaded int64
	lastPrint  time.Time
}

func NewProgress(total int64, start time.Time) *Progress {
	return &Progress{
		total: total,
		start: start,
	}
}

func (pw *Progress) Write(p []byte) (int, error) {
	n := len(p)
	pw.downloaded += int64(n)

	if time.Since(pw.lastPrint) > 150*time.Millisecond || pw.downloaded == pw.total {
		pw.Print()
		pw.lastPrint = time.Now()
	}
	return n, nil
}

func (pw *Progress) Print() {
	elapsed := time.Since(pw.start).Seconds()
	if elapsed == 0 {
		elapsed = 0.001
	}

	speedBytes := float64(pw.downloaded) / elapsed
	speedMB := speedBytes / megabyte
	downloadedMB := float64(pw.downloaded) / megabyte

	if pw.total > 0 {
		totalMB := float64(pw.total) / megabyte
		ratio := float64(pw.downloaded) / float64(pw.total)
		if ratio > 1 {
			ratio = 1
		}
		percent := ratio * 100

		filled := int(ratio * barWidth)
		bar := strings.Repeat("#", filled) + strings.Repeat("-", barWidth-filled)

		etaStr := "--:--"
		if speedBytes > 0 && pw.downloaded < pw.total {
			remainingSec := int(float64(pw.total-pw.downloaded) / speedBytes)
			etaStr = fmt.Sprintf("%02d:%02d", remainingSec/60, remainingSec%60)
		} else if pw.downloaded >= pw.total {
			etaStr = "00:00"
		}

		fmt.Printf("\r[%s] %3.0f%%  %.1f/%.1f MB  %.2f MB/s  ETA %s   ", bar, percent, downloadedMB, totalMB, speedMB, etaStr)
	} else {
		fmt.Printf("\r[Downloading...] %.1f MB  %.2f MB/s   ", downloadedMB, speedMB)
	}
}
