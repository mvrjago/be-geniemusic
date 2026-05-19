package utils

import (
	"github.com/disgoorg/log"
)

// LogInfo mencatat pesan info dengan timestamp
func LogInfo(format string, args ...interface{}) {
	log.Infof("[INFO] "+format, args...)
}

// LogError mencatat pesan error dengan timestamp
func LogError(format string, args ...interface{}) {
	log.Errorf("[ERROR] "+format, args...)
}

// LogDebug mencatat pesan debug (hanya jika level debug diaktifkan)
func LogDebug(format string, args ...interface{}) {
	log.Debugf("[DEBUG] "+format, args...)
}

// LogSuccess mencatat pesan sukses dengan emoji
func LogSuccess(format string, args ...interface{}) {
	log.Infof("✅ [SUCCESS] "+format, args...)
}

// LogWarning mencatat pesan warning
func LogWarning(format string, args ...interface{}) {
	log.Warnf("⚠️ [WARNING] "+format, args...)
}

// LogCommand mencatat command yang dijalankan user
func LogCommand(userID, userName, command string, guildID string) {
	log.Infof("📝 [COMMAND] User: %s (%s) | Command: /%s | Guild: %s", userName, userID, command, guildID)
}

// LogMusic mencatat aktivitas music
func LogMusic(action, trackTitle, guildID string) {
	log.Infof("🎵 [MUSIC] %s | Track: %s | Guild: %s", action, trackTitle, guildID)
}
