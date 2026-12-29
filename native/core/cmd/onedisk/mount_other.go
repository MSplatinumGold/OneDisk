//go:build !windows

package main

import (
	"errors"
	"strings"
)

func normalizeLetter(letter string) string {
	l := strings.ToUpper(strings.TrimSpace(letter))
	l = strings.TrimSuffix(l, "\\")
	if len(l) == 1 {
		l += ":"
	}
	if len(l) != 2 || l[1] != ':' || l[0] < 'A' || l[0] > 'Z' {
		return "Z:"
	}
	return l
}

func isDriveMounted(_ string) bool {
	return false
}

func mountVirtualDrive(_ string, _ string) error {
	return errors.New("подключение буквы диска доступно на Windows (на Android используйте «Файлы» / SAF)")
}

func unmountVirtualDrive(_ string) error {
	return errors.New("отключение буквы диска доступно на Windows")
}

func openInExplorer(_ string) error {
	return errors.New("открытие Проводника доступно на Windows")
}
