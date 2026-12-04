// Package resources embeds artwork shared with the native desktop shell.
package resources

import _ "embed"

//go:generate go run ../tools/icons -root ..

//go:embed tray.png
var TrayIcon []byte
