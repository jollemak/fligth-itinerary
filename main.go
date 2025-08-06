package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

func main() {

	if len(os.Args) < 2 {
		showUsage()
		return
	}

	if os.Args[1] == "-h" {
		showUsage()
		return
	}
	//
	if len(os.Args) != 4 {
		showUsage()
		os.Exit(0)
	}

	inputPath := os.Args[1]
	outputPath := os.Args[2]
	airportPath := os.Args[3]

	input, err := os.ReadFile(inputPath)
	if err != nil {
		fmt.Println("Input file", red+bold+underline+"not found"+reset)
		os.Exit(1)
	}
	if len(input) == 0 {
		fmt.Println("Input file", red+bold+underline+"empty"+reset)
		os.Exit(1)
	}

	airports, err := loadAirports(airportPath)
	if err != nil {
		fmt.Println(err)
		os.Exit(1)
	}

	// Process the input and get the colored and plain versions
	coloredOutput, plainOutput := prettifyLine(string(input), airports)

	if err := os.WriteFile(outputPath, []byte(plainOutput), 0644); err != nil {
		fmt.Println("Error writing output file:", err)
		os.Exit(1)
	}

	fmt.Printf("Itinerary processed and saved to %s", italic+yellow+outputPath+reset)

	reader := bufio.NewReader(os.Stdin)
	fmt.Print("\nDo you want to print to the console aswell? (y/n): ")
	response, _ := reader.ReadString('\n')
	response = strings.TrimSpace(response)

	if response == "y" {
		fmt.Println("\n" + coloredOutput)
	} else {
		os.Exit(0)
	}

}

func showUsage() {
	fmt.Println(italic + underline + "itinerary usage: " + reset)
	fmt.Println("go run . ./input.txt ./output.txt ./airport-lookup.csv")
}
