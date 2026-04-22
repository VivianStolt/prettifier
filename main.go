package main

import (
	//"bufio"
	"fmt"
	"io"
	. "main/constants"
	"main/prettifier"
	"os"
)

func printHelp() {
	fmt.Println("itinerary usage:\ngo run . ./input.txt ./output.txt ./airport-lookup.csv")
}

func main() {

	if len(os.Args) != 4 || (len(os.Args) == 2 && os.Args[1] == "-h") {
		printHelp()
		os.Exit(1)
	}
	input_text := os.Args[1]

	datamap, err := prettifier.CheckAirport(os.Args[3])
	if err != nil {
		fmt.Println(Red + File_Not_Found + Reset)
		os.Exit(1)
	}
	output_text, err := prettifier.GetInput(input_text, datamap)

	if err != nil {
		fmt.Println(Red + File_Not_Found + Reset)
		os.Exit(1)
	}
	output_file, err := os.Create(os.Args[2])
	if err != nil {
		fmt.Println(err)
		os.Exit(1)
	}
	_, err = io.WriteString(output_file, output_text)
	if err != nil {
		fmt.Println(err)
		os.Exit(1)
	}
	os.Exit(0)
}
