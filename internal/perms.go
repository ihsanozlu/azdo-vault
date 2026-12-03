package internal

import "os"

// Backups can contain service connection details, pipeline variables and
// internal URLs, so they are only readable by the current user.
const (
	backupDirPerm  os.FileMode = 0700
	backupFilePerm os.FileMode = 0600
)
