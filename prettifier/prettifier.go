package prettifier

import (
	"bufio"
	"fmt"
	"main/airportfinder"
	. "main/constants"
	"os"
	"regexp"
	"strings"
	"time"
)

// Trims the vertical whitespace and goes through the input file and calls processline() function
func GetInput(input_text string) (string, error) {

	file, err := os.Open(input_text)
	if err != nil {
		fmt.Println(Red + File_Not_Found + Reset)
		os.Exit(0)
	}
	defer file.Close()
	empty := false
	re := regexp.MustCompile(`(\\r|\\f|\\v|\\n|\x{000D}|\x{000C}|\x{000A}|\x{000B})`)

	var list []string
	scanner := bufio.NewScanner(file)

	for scanner.Scan() {
		line := scanner.Text()
		newLine := re.ReplaceAllStringFunc(line, func(match string) string {
			empty = true
			return "\n"
		})
		newLine = strings.TrimSpace(newLine)
		if newLine == "" {
			if empty {
				continue
			}
			empty = true
			list = append(list, newLine+"\n")
			continue
		}

		empty = false
		list = append(list, processline(newLine)+"\n")
	}

	return strings.Join(list, ""), err
}

// Uses regex to find patterns and replaces them with correct csv correspodence and time format
func processline(line string) string {
	nomemory := `?:`
	frontchecker := `^|[ \n]`
	hashchecker := `\*?##[A-Z]{4}|\*?#[A-Z]{3}`
	timeformat := `(?:D|T12|T24)`
	anythingbutbracket := `\([^)]*\)`
	endingchecker := `(?:[ \n,.?!]|$)`
	re := regexp.MustCompile(`((` + nomemory + frontchecker + `))(` + hashchecker + `|` + timeformat + anythingbutbracket + `)(` + endingchecker + `)`)
	output := re.ReplaceAllStringFunc(line, func(match string) string {
		var result string
		catch := re.FindStringSubmatch(match)
		prefix, code, suffix := catch[1], catch[2], catch[3]

		switch {
		case code[0:2] == "*#" || string(code[0]) == "#":

			if airportfinder.CheckAirport(code) == "" {
				result = prefix + code + suffix
			} else {
				result = airportfinder.CheckAirport(code)
			}
		case code[0:1] == "D":
			raw := code[2 : len(code)-1]
			tm, err := time.Parse(TIME_FORMAT, raw)
			if err != nil {
				return prefix + code + suffix
			}
			result = tm.Format("02 Jan 2006")
		case code[0:3] == "T12":
			raw := code[4 : len(code)-1]
			tm, err := time.Parse(TIME_FORMAT, raw)
			if err != nil {
				return prefix + code + suffix
			}
			result = tm.Format("03:04PM (-07:00)")
		case code[0:3] == "T24":
			raw := code[4 : len(code)-1]
			tm, err := time.Parse(TIME_FORMAT, raw)
			if err != nil {
				return prefix + code + suffix
			}
			result = tm.Format("15:04 (-07:00)")
		}
		return prefix + result + suffix
	})
	return output
}

// kuukausi=01, päivä=02, tunti=15/03PM, minuutti=04, sekuntti=05, vuosi=2006, zulu-time=Z07:00
