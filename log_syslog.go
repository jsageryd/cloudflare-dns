//go:build !windows && !plan9

package main

import "log/syslog"

func newInfoLogger() (func(string) error, error) {
	writer, err := syslog.New(0, "cloudflare-dns")
	if err != nil {
		return nil, err
	}
	return writer.Info, nil
}
