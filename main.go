package main

import (
	"fmt"
	"os"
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

		fmt.Printf("\nConverted %s\n", timecode)
		fmt.Println("========")
		for _, speedRate := range stdConvTimes {
			newSeconds := speedUpTime(seconds, speedRate)
			timeSaved := secondsToTimecode(seconds-newSeconds)
			newTimecode := secondsToTimecode(newSeconds)
			fmt.Printf("\n%vx:\nNew timecode %s\nTime saved: %s\n", speedRate, newTimecode, timeSaved)
		}
	}
}
