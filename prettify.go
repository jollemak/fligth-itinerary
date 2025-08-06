package main

import (
	"regexp"
	"strings"
)

//Colors and other formatting
const ( 
	red       = "\033[31m"
	green     = "\033[32m"
	yellow    = "\033[33m"
	blue      = "\033[34m"
	bold      = "\033[1m"
	underline = "\033[4m"
	italic    = "\033[3m"
	reset     = "\033[0m" // Reset color to default
)

// prettifyLine handles a one line
func prettifyLine(line string, airports map[string]Airport) (string, string) {

	line = strings.ReplaceAll(line, "\f", "\n")
	line = strings.ReplaceAll(line, "\v", "\n")
	line = strings.ReplaceAll(line, "\r\n", "\n")
	line = strings.ReplaceAll(line, "\r", "\n")

	//Removes multiple blank lines
	reBlank := regexp.MustCompile(`(\n{2,})`)
	line = reBlank.ReplaceAllString(line, "\n \n")

	//Checks for "*#" or "*##" and replaces code for municipality
	reCity := regexp.MustCompile(`\*#([A-Z]{3})|\*##([A-Z]{4})`)
	line = reCity.ReplaceAllStringFunc(line, func(code string) string {

		prefixCount := strings.Count(code, "#")
		//Removes prefix
		code = strings.TrimPrefix(code, "*#")
		code = strings.TrimPrefix(code, "#")
		if airport, found := airports[code]; found {
			return blue + airport.Municipality + reset
		}

		return "*" + strings.Repeat("#", prefixCount) + code
	})
  
	//Checks for "#" or "##" and replaces code for airport
	reAirport := regexp.MustCompile(`#([A-Z]{3})|##([A-Z]{4})`)
	line = reAirport.ReplaceAllStringFunc(line, func(code string) string {

		prefixCount := strings.Count(code, "#")
		//Removes prefix
		code = strings.TrimPrefix(code, "#")
		code = strings.TrimPrefix(code, "#")
		if airport, found := airports[code]; found {
			return yellow + airport.Name + reset
		}

		return strings.Repeat("#", prefixCount) + code
	})

	//Prettifies the dates and times
	line = processDatesTime(line)

	// Split the line into two parts: one with colors and one without
	coloredOutput := line // This has the ANSI color codes
	plainOutput := regexp.MustCompile(`\033\[[0-9;]*[m]`).ReplaceAllString(line, "")

	return coloredOutput, plainOutput
}
