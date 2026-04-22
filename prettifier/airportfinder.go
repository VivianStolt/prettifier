package prettifier

import (
	"encoding/csv"
	"fmt"
	"io"
	. "main/constants"
	"os"
	"regexp"
	"slices"
	"strings"
)

// maps airports and cities
func CheckAirport(input string) (map[string]string, error) {
	file, err := os.Open(input)
	if err != nil {
		fmt.Println(Red + CSV_Not_Found + Reset)
		return nil, err
	}
	r := csv.NewReader(file)
	datamap := make(map[string]string)

	defer file.Close()
	header, _ := r.Read()
	if len(header) != 6 {
		fmt.Println(Red + Malformed + Reset)
		return nil, err
	}
	for _, i := range header {
		if strings.TrimSpace(i) == "" {
			fmt.Println(Red + Malformed + Reset)
			return nil, err
		}
	}

	//Gives the header's order number
	h_name := slices.Index(header, "name")
	h_icao := slices.Index(header, "icao_code")
	h_iata := slices.Index(header, "iata_code")
	h_city := slices.Index(header, "municipality")
	h_iso := slices.Index(header, "iso_country")
	h_coordinates := slices.Index(header, "coordinates")
	if h_name == -1 || h_icao == -1 || h_iata == -1 || h_city == -1 || h_iso == -1 || h_coordinates == -1 {
		fmt.Println(Red + strings.Join(header, ",") + Reset)
		fmt.Println(Red + Malformed + Reset)
		return nil, err
	}
	for {
		row, err := r.Read()
		if err == io.EOF {
			break
		}

		if len(row) != 6 {
			fmt.Println(len(row))
			fmt.Println(Red + Malformed + Reset)
			return nil, err
		}

		for _, i := range row {
			if strings.TrimSpace(i) == "" {
				fmt.Println(Red + Malformed + Reset)
				return nil, err
			}
		}
		reicao := regexp.MustCompile(`[A-Z]{4}`)
		reiata := regexp.MustCompile(`[A-Z]{3}`)
		name := row[h_name]
		icao := row[h_icao]
		iata := row[h_iata]
		city := row[h_city]
		if len(icao) != 4 || len(iata) != 3 {
			fmt.Println(Red + Malformed + Reset)
			return nil, err
		}

		if !reicao.MatchString(icao) || !reiata.MatchString(iata) {
			fmt.Println(icao)
			fmt.Println(iata)
			fmt.Println(Red + Malformed + Reset)
			return nil, err
		}

		datamap["##"+icao] = name
		datamap["*##"+icao] = city
		datamap["#"+iata] = name
		datamap["*#"+iata] = city
	}

	return datamap, err
}
