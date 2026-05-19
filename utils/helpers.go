package utils

import (
	"fmt"

	"github.com/disgoorg/disgolink/v4/lavalink"
)

// FormatPosition untuk format posisi pemutaran
func FormatPosition(position lavalink.Duration) string {
	if position == 0 {
		return "0:00"
	}
	return fmt.Sprintf("%d:%02d", position.Minutes(), position.SecondsPart())
}

// FormatDuration untuk format durasi track (menerima lavalink.Duration)
func FormatDuration(duration lavalink.Duration) string {
	if duration == 0 {
		return "0:00"
	}
	seconds := int64(duration) / 1000
	minutes := seconds / 60
	secs := seconds % 60
	return fmt.Sprintf("%d:%02d", minutes, secs)
}
