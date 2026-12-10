//go:build !linux

package main

import (
	"context"
	"errors"
)

func notifyFiles(context.Context, string, []string) (<-chan struct{}, error) {
	return nil, errors.New("inotify is Linux-only")
}
