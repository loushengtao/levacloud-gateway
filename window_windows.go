package main

import (
	"encoding/json"
	"fmt"
	"io"
	"net/url"
	"os"
)

// The native window starts the engine with anonymous pipes. The ephemeral
// management session never appears in the process arguments or on disk.
func showWindow(page string) {
	if len(os.Args) != 2 || os.Args[1] != "--desktop-host" {
		return
	}
	u, err := url.Parse(page)
	if err != nil {
		return
	}
	if err = json.NewEncoder(os.Stdout).Encode(map[string]string{"base": baseURL, "session": u.Fragment, "version": version}); err != nil {
		return
	}
	// EOF also shuts down the gateway if the desktop host crashes.
	_, _ = io.Copy(io.Discard, os.Stdin)
}
func showError(message string) { fmt.Fprintln(os.Stderr, message) }
