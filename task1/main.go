package main

import (
	"errors"
	"fmt"
	"math"
	"strings"
)

const (
	_        = iota
	KB int64 = 1 << (10 * iota)
	MB
	GB
	TB
)

const (
	SecondsPerMinute = 60
	SecondsPerHour   = 60 * SecondsPerMinute
)

const invalid = "invalid"

func HumanSize(bytes int64) string {
	switch {
	case bytes < 0:
		return invalid
	case bytes < KB:
		return fmt.Sprintf("%d B", bytes)
	case bytes < MB:
		return formatUnit(bytes, KB, "KB")
	case bytes < GB:
		return formatUnit(bytes, MB, "MB")
	case bytes < TB:
		return formatUnit(bytes, GB, "GB")
	default:
		return formatUnit(bytes, TB, "TB")
	}
}

func formatUnit(bytes, unit int64, name string) string {
	return fmt.Sprintf("%.2f %s", float64(bytes)/float64(unit), name)
}

// Example: "2h 16m 09s"
func FormatDuration(seconds int) string {
	if seconds < 0 {
		return invalid
	}

	h := seconds / SecondsPerHour
	m := seconds % SecondsPerHour / SecondsPerMinute
	s := seconds % SecondsPerMinute

	switch {
	case h > 0:
		return fmt.Sprintf("%dh %02dm %02ds", h, m, s)
	case m > 0:
		return fmt.Sprintf("%dm %02ds", m, s)
	default:
		return fmt.Sprintf("%ds", s)
	}
}

func ReadingTime(pages int, pagesPerHour float64) (string, error) {
	switch {
	case pages < 0:
		return "", errors.New("pages must not be negative")
	case pagesPerHour <= 0:
		return "", errors.New("pages per hour must be positive")
	}

	hours := float64(pages) / pagesPerHour
	seconds := int(math.Round(hours * float64(SecondsPerHour)))
	return FormatDuration(seconds), nil
}

func printReadingTime(pages int, pagesPerHour float64) {
	duration, err := ReadingTime(pages, pagesPerHour)
	if err != nil {
		fmt.Println("error:", err)
		return
	}
	fmt.Printf("%d pages at %g pages/hour: %s\n", pages, pagesPerHour, duration)
}

func main() {
	fmt.Println(strings.Join([]string{
		HumanSize(0), HumanSize(512), HumanSize(KB + KB/2), HumanSize(5 * MB),
	}, " | "))

	fmt.Println(strings.Join([]string{
		HumanSize(3 * GB), HumanSize(TB), HumanSize(-1),
	}, " | "))

	fmt.Println(strings.Join([]string{
		FormatDuration(2*SecondsPerHour + 5*SecondsPerMinute + 9),
		FormatDuration(5*SecondsPerMinute + 9),
		FormatDuration(9),
		FormatDuration(-1),
	}, " | "))

	printReadingTime(352, 40)
	printReadingTime(120, 45)
	printReadingTime(100, 0)
}
