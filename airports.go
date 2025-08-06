package main

import (
	"encoding/csv"
	"fmt"
	"os"
)

type Airport struct {
	Name         string
	Country      string
	Municipality string
	ICAOcode     string
	IATAcode     string
	Coordinates  string
}

// Function for opening the csv file and paring it into a map of Airport structs
func loadAirports(path string) (map[string]Airport, error) {

	//Opens the file form path
	file, err := os.Open(path)
	if err != nil {
		fmt.Println("Airport lookup", bold + underline + red + "not found" + reset) //Added formatting to error
		os.Exit(1)

	}
	defer file.Close()

	//Reads the csv file
	reader := csv.NewReader(file)
	records, err := reader.ReadAll()
	if err != nil {
		fmt.Println("Airport lookup", bold + underline + red + "malformed" + reset)
		os.Exit(1)
	}

	// Get the header row
	headers := records[0]

	// Find the column indices for all columns
	nameIndex := -1
	countryIndex := -1
	municipalityIndex := -1
	icaoCodeIndex := -1
	iataCodeIndex := -1
	coordinatesIndex := -1

	//Looks for header row indicies so the column order doesnt matter.
	for i, header := range headers {
		switch header {
		case "name":
			nameIndex = i
		case "iso_country":
			countryIndex = i
		case "municipality":
			municipalityIndex = i
		case "icao_code":
			icaoCodeIndex = i
		case "iata_code":
			iataCodeIndex = i
		case "coordinates":
			coordinatesIndex = i
		}
	}

	// Check if all required header columns were found
	if nameIndex == -1 || countryIndex == -1 || municipalityIndex == -1 || icaoCodeIndex == -1 || iataCodeIndex == -1 || coordinatesIndex == -1 {
		
		fmt.Println("Airport lookup", bold + underline + red + "malformed" + reset)
		 os.Exit(1)
	}
  
	//Check if rest of the columns are missing
	for _, record := range records {
		if record[0] == "" ||
			record[1] == "" ||
			record[2] == "" ||
			record[3] == "" ||
			record[4] == "" ||
			record[5] == "" {

				fmt.Println("Airport lookup", bold + underline + red +  "malformed" + reset)
			os.Exit(1) 
		}

	}

	airports := make(map[string]Airport)

	//Checks for IATA and ICAO codes

	for _, record := range records[1:] {
		airport := Airport{
			Name:         record[nameIndex],
			Country:      record[countryIndex],
			Municipality: record[municipalityIndex],
			ICAOcode:     record[icaoCodeIndex],
			IATAcode:     record[iataCodeIndex],
			Coordinates:  record[coordinatesIndex],
		}

		if airport.ICAOcode != "" {
			airports[airport.ICAOcode] = airport
		}
		if airport.IATAcode != "" {
			airports[airport.IATAcode] = airport
		}
	}

	return airports, nil
}
