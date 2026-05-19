package utils

import (
	"fmt"

	"github.com/disgoorg/disgolink/v4/lavalink"
)

// GenerateProgressBar membuat progress bar dengan panjang 20 karakter
func GenerateProgressBar(current, total lavalink.Duration) string {
	if total == 0 {
		return "▱▱▱▱▱▱▱▱▱▱▱▱▱▱▱▱▱▱▱▱"
	}

	currentMS := int64(current)
	totalMS := int64(total)

	progress := int(float64(currentMS) / float64(totalMS) * 20)
	if progress > 20 {
		progress = 20
	}

	bar := ""
	for i := 0; i < 20; i++ {
		if i < progress {
			bar += "●"
		} else {
			bar += "▱"
		}
	}
	return bar
}

// FormatTime membuat format waktu MM:SS dari lavalink.Duration
func FormatTime(duration lavalink.Duration) string {
	if duration == 0 {
		return "0:00"
	}
	seconds := int64(duration) / 1000
	minutes := seconds / 60
	secs := seconds % 60
	return fmt.Sprintf("%d:%02d", minutes, secs)
}
