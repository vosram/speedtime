package main

import (
	"fmt"
	"os"

	"github.com/jedib0t/go-pretty/v6/table"
)

func main() {
	rawTimes := os.Args[1:]
	stdConvTimes := []float64{1.25, 1.5, 1.75, 2}
	for _, timecode := range rawTimes {
		seconds, err := convertStrToSeconds(timecode)
		if err != nil {
			fmt.Println(err)
			continue
		}

		t := table.NewWriter()
		t.AppendHeader(table.Row{fmt.Sprintf("Converted %s", timecode)})
		row := table.Row{}
		for _, speedRate := range stdConvTimes {
			newSeconds := speedUpTime(seconds, speedRate)
			timeSaved := secondsToTimecode(seconds - newSeconds)
			newTimecode := secondsToTimecode(newSeconds)
			row = append(row, fmt.Sprintf("%vx\nNew time:   %s\nTime saved: %s", speedRate, newTimecode, timeSaved))
		}
		t.AppendRow(row)
		fmt.Println(t.Render())
		fmt.Printf("\n")
	}
}
