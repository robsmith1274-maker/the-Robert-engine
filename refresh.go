package Robert

import (
	"os/exec"
	"regexp"
	"runtime"
	"strconv"
	"strings"
)

func monitorRefreshRate() int {
	switch runtime.GOOS {
	case "windows":
		return windowsRefreshRate()
	case "linux":
		return linuxRefreshRate()
	case "darwin":
		return darwinRefreshRate()
	default:
		return 60
	}
}

func windowsRefreshRate() int {
	out, err := exec.Command("powershell", "-NoProfile", "-Command",
		"(Get-CimInstance Win32_VideoController).CurrentRefreshRate").Output()
	if err != nil {
		return 60
	}
	rate, err := strconv.Atoi(strings.TrimSpace(string(out)))
	if err != nil || rate < 1 {
		return 60
	}
	return rate + 1
}

func linuxRefreshRate() int {
	out, err := exec.Command("xrandr").Output()
	if err != nil {
		return 60
	}
	re := regexp.MustCompile(`([\d.]+)\*`)
	match := re.FindSubmatch(out)
	if match == nil {
		return 60
	}
	rate, err := strconv.ParseFloat(string(match[1]), 64)
	if err != nil || rate < 1 {
		return 60
	}
	return int(rate + 0.5) // round instead of truncate
}

func darwinRefreshRate() int {
	out, err := exec.Command("system_profiler", "SPDisplaysDataType").Output()
	if err != nil {
		return 60
	}
	re := regexp.MustCompile(`([0-9.]+)\s*Hz`)
	match := re.FindSubmatch(out)
	if match == nil {
		return 60
	}
	rate, err := strconv.ParseFloat(string(match[1]), 64)
	if err != nil || rate < 1 {
		return 60
	}
	return int(rate)
}
