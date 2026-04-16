package main

import (
	//"bufio"
	"main/prettifier"
	"os"
	"fmt"
)

func main(){
	

	if len(os.Args)!= 4 || os.Args[1]  == "-h" {
		// printHelp()
		print("8")
		return
	}
	collection := os.Args[1]
	airportpath := os.Args[3]

	output, _ := prettifier.GetInput(collection, airportpath)

	fmt.Println(output)

}