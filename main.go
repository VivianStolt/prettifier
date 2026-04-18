package main

import (
	//"bufio"
	"main/prettifier"
	"os"
	"fmt"
	"io"
)

func printHelp() {
	fmt.Println("itinerary usage:\ngo run . ./input.txt ./output.txt ./airport-lookup.csv")
}

func main(){
	

	if len(os.Args)!= 4 {
		fmt.Println("itinerary usage:\ngo run . ./input.txt ./output.txt ./airport-lookup.csv")
		return
	}
	input_text := os.Args[1]
	output_name := os.Args[2]
	csv_file := os.Args[3]
	if input_text[len(input_text)-4:] != ".txt" || output_name[len(output_name)-4:] != ".txt" || csv_file[len(csv_file)-4:] != ".csv" {
		fmt.Println("Missing the correct files.\n")
		printHelp()
		return
	}

	output_text, err := prettifier.GetInput(input_text)
	if err != nil {
		fmt.Println(err)
		return
	}
	output_file, err := os.Create(os.Args[2])
	if err != nil {
		fmt.Println(err)
		return
	}
	_, err = io.WriteString(output_file, output_text)
	if err != nil {
		fmt.Println(err)
		return
	}

	
}