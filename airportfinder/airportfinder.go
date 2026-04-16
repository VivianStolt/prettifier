package airportfinder

import (
	"encoding/csv"
	"os"
	"io"
	"fmt"
	"strings"
)
//map airports and cities
func CheckAirport(match string) string {

	match = strings.TrimSpace(match)
	file, err := os.Open(os.Args[3])
	r := csv.NewReader(file)
	datamap := make(map[string]string)

	if err != nil {
		return "error"
	}
	defer file.Close()
	r.Read()
	for {
		row, err := r.Read()
		if err == io.EOF {
			break
		}
		name := row[0]
		icao := row[4]
		iata := row[3]
		city := row[2]
		
		datamap["#" + icao] = name
		datamap["*#" + icao] = city
		datamap["##" + iata] = name
		datamap["*##" + iata] = city
	}

	return datamap[match]
}

