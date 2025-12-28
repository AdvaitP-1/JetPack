package resources

import (
	"errors"
	"fmt"
	"strconv"
	"strings"
)

func ParseMemory(s string) (uint64, error) {
	if s == "" {
		return 0, errors.New("empty memory string")
	}

	s = strings.TrimSpace(s)
	if len(s) == 0 {
		return 0, errors.New("empty memory string")
	}

	var num string
	var unit string
	for i, c := range s {
		if c >= '0' && c <= '9' || c == '.' {
			num += string(c)
		} else {
			unit = s[i:]
			break
		}
	}

	if num == "" {
		return 0, fmt.Errorf("no numeric value in memory string: %s", s)
	}

	value, err := strconv.ParseFloat(num, 64)
	if err != nil {
		return 0, fmt.Errorf("parse numeric value: %w", err)
	}

	multiplier := uint64(1)
	switch strings.ToUpper(strings.TrimSpace(unit)) {
	case "", "B":
		multiplier = 1
	case "K", "KB":
		multiplier = 1024
	case "M", "MB":
		multiplier = 1024 * 1024
	case "G", "GB":
		multiplier = 1024 * 1024 * 1024
	case "T", "TB":
		multiplier = 1024 * 1024 * 1024 * 1024
	default:
		return 0, fmt.Errorf("unknown unit: %s", unit)
	}

	return uint64(value * float64(multiplier)), nil
}

func FormatMemory(bytes uint64) string {
	const (
		KB = 1024
		MB = 1024 * KB
		GB = 1024 * MB
		TB = 1024 * GB
	)

	switch {
	case bytes >= TB:
		return fmt.Sprintf("%.2fT", float64(bytes)/float64(TB))
	case bytes >= GB:
		return fmt.Sprintf("%.2fG", float64(bytes)/float64(GB))
	case bytes >= MB:
		return fmt.Sprintf("%.2fM", float64(bytes)/float64(MB))
	case bytes >= KB:
		return fmt.Sprintf("%.2fK", float64(bytes)/float64(KB))
	default:
		return fmt.Sprintf("%dB", bytes)
	}
}

func CPUQuota(cores float64) (quota int64, period int64) {
	period = 100000
	if cores <= 0 {
		return -1, period
	}
	quota = int64(cores * float64(period))
	return quota, period
}


