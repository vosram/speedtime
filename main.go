package main

import (
	"fmt"
	"os"

	"github.com/jedib0t/go-pretty/v6/table"
)

func main() {
	rawTimes := os.Args[1:]
	stdConvTimes := []float64{1.25, 1.5, 1.75, 2}
	totalSeconds := 0
	hasValidTimecode := false
	for _, timecode := range rawTimes {
		seconds, err := convertStrToSeconds(timecode)
		if err != nil {
			fmt.Println(err)
			continue
		}

		totalSeconds += seconds
		hasValidTimecode = true
		renderConversions(fmt.Sprintf("Converted %s", timecode), seconds, stdConvTimes)
	}

	if hasValidTimecode {
		renderConversions(fmt.Sprintf("Total time: %s", secondsToTimecode(totalSeconds)), totalSeconds, stdConvTimes)
	}
}

func renderConversions(title string, seconds int, speedRates []float64) {
	t := table.NewWriter()
	t.AppendHeader(table.Row{title})
	row := table.Row{}
	for _, speedRate := range speedRates {
		newSeconds := speedUpTime(seconds, speedRate)
		timeSaved := secondsToTimecode(seconds - newSeconds)
		newTimecode := secondsToTimecode(newSeconds)
		row = append(row, fmt.Sprintf("%vx\nNew time:   %s\nTime saved: %s", speedRate, newTimecode, timeSaved))
	}
	t.AppendRow(row)
	fmt.Println(t.Render())
	fmt.Println()
}
