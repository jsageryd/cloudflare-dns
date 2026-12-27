//go:build windows || plan9

package main

import "os"

// log/syslog has no local writer on these platforms.
func newInfoLogger() (func(string) error, error) {
	return func(message string) error {
		_, err := os.Stderr.WriteString(message)
		return err
	}, nil
}
