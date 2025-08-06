# Itinerary-prettifier

This program reads an input file containing flight itinerary data, processes it, and writes the results to an output file. It also prompts the user to choose whether to print the processed data to the console.

## Usage

**Required files:**

* `input.txt`: Path to the input file containing the flight itinerary data.
* `airport-lookup.csv`: Path to a CSV file containing airport codes and their corresponding names.

## Running the program:

1. Ensure that the input and airport lookup files exist and are in the correct locations.
2. Run the program with the following command:

```bash
go run . ./input.txt./output.txt./airport-lookup.csv
```
3. The program will create or save to ./output.txt and prompt you with: "Do you want to print to console? (y/n):" 

## Input File Format

The input file should contain flight itinerary data, including airport IATA codes, ICAO codes, and ISO 8601 standard times. The program will "prettify" this data, making it more user-friendly in the output file.

**Note:** The program only modifies IATA codes, ICAO codes, and timestamps. All other words and characters in the input file will remain unchanged in the output.

## Example

If your input file (`input.txt`) contains data like:

```
Flight from *#LHR to #JFK on T12(2007-04-05T12:30−02:00)
Departure from *##EFHK arriving at ##KJFK on T24(2084-04-13T17:54Z)
```

The program will process it and produce output like:

```
Flight from London to John F Kennedy International Airport on 12:30PM (-02:00)
Departure from Helsinki arriving at John F Kennedy International Airport on 17:54 (+00:00)
```


This shows how the program replaces IATA codes (`#`) with airport names, ICAO codes (`##`) with airport names,  and if you put `*` in front of the code, it uses the city name instead. It also converts ISO 8601 timestamps to a readable format and leaves other words unchanged.
