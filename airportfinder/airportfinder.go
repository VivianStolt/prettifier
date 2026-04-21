package airportfinder

import (
	"encoding/csv"
	"fmt"
	"io"
	. "main/constants"
	"os"
	"slices"
	"strings"
)

// map airports and cities
func CheckAirport(match string) string {

	match = strings.TrimSpace(match)
	file, err := os.Open(os.Args[3])
	if err != nil {
		fmt.Println(Red + CSV_Not_Found + Reset)
		os.Exit(0)
	}
	r := csv.NewReader(file)
	datamap := make(map[string]string)

	defer file.Close()
	header, _ := r.Read()
	if len(header) != 6 {
		fmt.Println(Red + Malformed + Reset)
		os.Exit(0)
	}
	for _, i := range header {

		if i == "" {
			fmt.Println(Red + Malformed + Reset)
			os.Exit(0)
		}
	}

	//Gives the header's order number
	h_name := slices.Index(header, "name")
	h_icao := slices.Index(header, "icao_code")
	h_iata := slices.Index(header, "iata_code")
	h_city := slices.Index(header, "municipality")
	if h_name == -1 || h_icao == -1 || h_iata == -1 || h_city == -1 {
		fmt.Println(Red + strings.Join(header, ",") + Reset)
		fmt.Println(Red + Malformed + Reset)
		os.Exit(0)
	}
	for {
		row, err := r.Read()
		if err == io.EOF {
			break
		}
		if len(row) != 6 {
			fmt.Println(len(row))
			fmt.Println(Red + Malformed + Reset)
			os.Exit(0)
		}
		for _, i := range row {
			if i == "" {
				fmt.Println(Red + Malformed + Reset)
				os.Exit(0)
			}
		}
		name := row[h_name]
		icao := row[h_icao]
		iata := row[h_iata]
		city := row[h_city]

		datamap["##"+icao] = name
		datamap["*##"+icao] = city
		datamap["#"+iata] = name
		datamap["*#"+iata] = city
	}

	return datamap[match]
}
