//go:build windows

package main

import (
	"fmt"
	"os"
	"os/exec"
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

func isDriveMounted(letter string) bool {
	l := normalizeLetter(letter)
	_, err := os.Stat(l + "\\")
	return err == nil
}

func mountVirtualDrive(letter string, davURL string) error {
	l := normalizeLetter(letter)
	// Сначала пробуем тихо запустить службу WebClient, если она остановлена.
	_ = exec.Command("sc", "start", "WebClient").Run()
	cmd := exec.Command("net", "use", l, davURL, "/persistent:no")
	out, err := cmd.CombinedOutput()
	if err != nil {
		msg := strings.TrimSpace(string(out))
		if msg == "" {
			msg = err.Error()
		}
		return fmt.Errorf("не удалось подключить диск %s: %s (если Windows пишет про сеть, запустите один раз от администратора: sc start WebClient)", l, msg)
	}
	return nil
}

func unmountVirtualDrive(letter string) error {
	l := normalizeLetter(letter)
	cmd := exec.Command("net", "use", l, "/delete", "/yes")
	out, err := cmd.CombinedOutput()
	if err != nil {
		msg := strings.TrimSpace(string(out))
		if msg == "" {
			msg = err.Error()
		}
		return fmt.Errorf("не удалось отключить диск %s: %s", l, msg)
	}
	return nil
}

func openInExplorer(letter string) error {
	l := normalizeLetter(letter)
	return exec.Command("explorer.exe", l+"\\").Start()
}
