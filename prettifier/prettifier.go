package prettifier

import (
	"bufio"
	"os"
	"regexp"
	"time"
	"main/airportfinder"
	"strings"
	."main/constants"
	"fmt"
)
const TIME_FORMAT = "2006-01-02T15:04Z07:00"
func GetInput(input_text string) (string, error) {

	file, err := os.Open(input_text)
	if os.IsNotExist(err) {
		fmt.Println(Red + File_Not_Found + Reset)
		os.Exit(0)
	}
	if err != nil {
		fmt.Println(Red + File_Not_Found + Reset)
		os.Exit(0)
	}
	defer file.Close()
	empty := false
	re := regexp.MustCompile(`(\\r|\\f|\\v|\\n)`)

	var list []string
	scanner := bufio.NewScanner(file)
	
	for scanner.Scan() {
		line := scanner.Text()
		newLine:= re.ReplaceAllString(line, "\n")
		if newLine == "" {
			if empty {
				continue	
			}
			empty = true
			list = append(list, newLine + "\n")
			continue
		} 
		if newLine != "" {
		
			empty = false
		}
		list = append(list, processline(newLine)+"\n")
	}

	return strings.Join(list, ""), err
}

func processline(line string) string {
	re := regexp.MustCompile(`((\*?)(#[A-Z]{3}))|((\*?)(##[A-Z]{4}))|((D|T12|T24)(\()(.*)(\)))`)
	output := re.ReplaceAllStringFunc(line, func (match string)string {
		var result string
		switch {
		case match[0:2] == "*#" || match[0:1] == "#":
			if airportfinder.CheckAirport(match) == ""{
				result = match
			}else{
				result = airportfinder.CheckAirport(match)
			}
		case match[0:1] == "D":
			raw := match[2:len(match)-1]
			tm, err := time.Parse(TIME_FORMAT, raw)
			if err != nil { 
				return raw
			}
			result = tm.Format("2 Jan 2006")
		case match[0:3] == "T12":
			raw := match[4:len(match)-1]
			tm, err := time.Parse(TIME_FORMAT, raw)
			if err != nil { 
				return raw
			}
			result = tm.Format("03:04PM (-07:00)")
		case match[0:3] == "T24":
			raw := match[4:len(match)-1]
			tm, err := time.Parse(TIME_FORMAT, raw)
			if err != nil { 
				return raw
			}
			result = tm.Format("15:04 (-07:00)")
		}
		return result
	})
	return output
}
 // kuukausi=01, päivä=02, tunti=15/03PM, minuutti=04, sekuntti=05, vuosi=2006, zulu-time=Z07:00