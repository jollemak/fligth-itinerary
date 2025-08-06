package main

import (
	"fmt"
	"regexp"
	"strings"
	"time"
)

func processDatesTime(line string) string {

	// Define regular expressions for date and time codes
	dateRegex := regexp.MustCompile(`D\((.*?)\)`)
	time12Regex := regexp.MustCompile(`T12\((.*?)\)`)
	time24Regex := regexp.MustCompile(`T24\((.*?)\)`)

	const timeLayout = "2006-01-02T15:04-07:00"
	const zuluTimeLayout = "2006-01-02T15:04Z" // Layout for Zulu time

	// Replace date codes
	line = dateRegex.ReplaceAllStringFunc(line, func(match string) string {
		dateStr := dateRegex.FindStringSubmatch(match)[1]
		// Replace the "−" with "-" in the date string
		dateStr = strings.Replace(dateStr, "−", "-", -1)

		// If dateStr ends with "Z", remove it and parse without time zone
		if strings.HasSuffix(dateStr, "Z") {
			dateStr = strings.TrimSuffix(dateStr, "Z")
			t, err := time.Parse("2006-01-02T15:04", dateStr) // Parse without time zone
			if err != nil {
				return match // Return original match if parsing fails
			}
			return t.Format("02 Jan 2006")
		} else {
			// Parse with the original timeLayout if there's no "Z"
			t, err := time.Parse(timeLayout, dateStr)
			if err != nil {
				return match // Return original match if parsing fails
			}
	
			return t.Format("02 Jan 2006") 
		}
	})

	// Replace 12-hour time codes
	line = time12Regex.ReplaceAllStringFunc(line, func(match string) string {
		time12Str := time12Regex.FindStringSubmatch(match)[1]
		// Replace the "−" with "-" in the time string
		time12Str = strings.Replace(time12Str, "−", "-", -1)

	if strings.HasSuffix(time12Str, "Z") {
			// Parse with Zulu time layout
			t12, err := time.Parse(zuluTimeLayout, time12Str)
			if err != nil {
				return match // Return original match if parsing fails
			}
			return t12.Format("03:04PM (+00:00)")
		} else {
			// Parse with regular time layout
			t12, err := time.Parse(timeLayout, time12Str)
			if err != nil {
				return match // Return original match if parsing fails
			}
			offset := t12.Format("-07:00")
			if strings.HasPrefix(offset, "+") {
				return fmt.Sprintf("%s (%s)", t12.Format("03:04PM"), green+offset+reset) // Green for +offset
			} else {
				return fmt.Sprintf("%s (%s)", t12.Format("03:04PM"), red+offset+reset) // Red for -offset
			}
		}
	})

	// Replace 24-hour time codes
	line = time24Regex.ReplaceAllStringFunc(line, func(match string) string {
		time24Str := time24Regex.FindStringSubmatch(match)[1]
		// Replace the "−" with "-" in the time string
		time24Str = strings.Replace(time24Str, "−", "-", -1)

		if strings.HasSuffix(time24Str, "Z") {
			// Parse with Zulu time layout
			t24, err := time.Parse(zuluTimeLayout, time24Str)
			if err != nil {
				return match // Return original match if parsing fails
			}
			return t24.Format("15:04 (+00:00)") 
		} else {
			// Parse with regular time layout
			t24, err := time.Parse(timeLayout, time24Str)
			if err != nil {
				return match // Return original match if parsing fails
			}
			offset := t24.Format("-07:00")
			if strings.HasPrefix(offset, "+") {
				return fmt.Sprintf("%s (%s)", t24.Format("15:04"), green+offset+reset) // Green for +offset
			} else {
				return fmt.Sprintf("%s (%s)", t24.Format("15:04"), red+offset+reset) // Red for -offset
			}
		}
	})

	return line
}