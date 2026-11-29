package reminders

import "time"

// SetSendWindow shortens the send window of a tick and returns the restore.
func SetSendWindow(d time.Duration) (restore func()) {
	old := sendWindow
	sendWindow = d
	return func() { sendWindow = old }
}
