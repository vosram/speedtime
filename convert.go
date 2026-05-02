package main

import (
	"errors"
	"fmt"
	"strconv"
	"strings"
)

func convertStrToSeconds(time string) (totalSeconds int, err error) {
	parts := strings.Split(time, ":")

	switch len(parts) {
	case 3:
		// times like 00:00:00
		hours, err := strconv.Atoi(parts[0])
		if err != nil {
			return totalSeconds, fmt.Errorf("Hours value is not a valid: %w", err)
		}
		minutes, err := strconv.Atoi(parts[1])
		if err != nil {
			return totalSeconds, fmt.Errorf("Minutes value is not a valid: %w", err)
		}
		seconds, err := strconv.Atoi(parts[2])
		if err != nil {
			return totalSeconds, fmt.Errorf("Seconds value is not a valid: %w", err)
		}
		totalSeconds = (hours * 3600) + (minutes * 60) + seconds
		return totalSeconds, nil
	case 2:
		// times like 00:00
		minutes, err := strconv.Atoi(parts[0])
		if err != nil {
			return totalSeconds, fmt.Errorf("Minutes value is not a valid: %w", err)
		}
		seconds, err := strconv.Atoi(parts[1])
		if err != nil {
			return totalSeconds, fmt.Errorf("Seconds value is not a valid: %w", err)
		}
		totalSeconds = (minutes * 60) + seconds
		return totalSeconds, nil
	default:
		return totalSeconds, errors.New("Not a valid timecode like 00:00:00 or 00:00")
	}
}

func speedUpTime(seconds int, speed float64) (newSeconds int) {
	newSeconds = int(float64(seconds) / speed)
	return newSeconds
}

func secondsToTimecode(seconds int) string {
	hoursVal := seconds / 3600
	minutesVal := (seconds - (hoursVal * 3600)) / 60
	secondsVal := seconds - (hoursVal * 3600) - (minutesVal * 60)

	if hoursVal > 0 {
		return fmt.Sprintf("%02d:%02d:%02d", hoursVal, minutesVal, secondsVal)
	}
		return fmt.Sprintf("%02d:%02d", minutesVal, secondsVal)
}
