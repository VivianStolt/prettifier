# Airport Data Converter

A command-line utility designed to parse text containing encoded airport codes and ISO 8601 timestamps, converting them into human-readable airport names and customer-friendly date/time formats.

## Features

- **Airport Code Resolution**: Converts IATA (#AAA) and ICAO (##AAAA) codes using an external CSV database.
- **Date Transformation**: Converts ISO 8601 strings into standard DD-Mmm-YYYY formats.
- **Time Transformation**: Supports both 12-hour and 24-hour clock formats with timezone offset preservation.
- **Data Integrity**: Validates CSV lookup files and date strings to ensure accuracy.

## Data Specifications

### Airport Codes
The tool identifies codes based on hash-tag prefixes:
- **IATA**: Single hash followed by three letters (e.g., `#LAX`).
- **ICAO**: Double hash followed by four letters (e.g., `##EGLL`).

If a code is not found in the lookup file, it remains unchanged in the output.

### Airport Lookup CSV
The program requires a CSV file with the following columns (the order doesn't matter):
1. `name`
2. `iso_country`
3. `municipality`
4. `icao_code`
5. `iata_code`
6. `coordinates`

**Validation Rules:**
- The first row must be a header.
- No columns can be missing.
- No cells can be empty/blank.
- Failure to meet these rules results in an "Airport lookup malformed" error.

### Date and Time Formats
Input must follow the ISO 8601 standard within specific wrappers:

- **Dates**: `D(YYYY-MM-DDThh:mm±hh:mm)` -> Output: `DD Mmm YYYY` (e.g., `05 Apr 2007`).
- **12-Hour Time**: `T12(YYYY-MM-DDThh:mm±hh:mm)` -> Output: `hh:mmAM/PM (±hh:mm)`.
- **24-Hour Time**: `T24(YYYY-MM-DDThh:mm±hh:mm)` -> Output: `hh:mm (±hh:mm)`.
- **Zulu Time**: Offsets marked as `Z` are converted to `(+00:00)`.

## Error Handling

The program performs strict validation. In the event of an error, no output file is created or overwritten.

- **Missing Input**: Displays "Input not found".
- **Missing Lookup**: Displays "Airport lookup not found".
- **Malformed Lookup**: Displays "Airport lookup malformed" (triggered by missing columns or blank data).
- **Malformed Dates/Codes**: These are left unchanged in the text.
- **Usage Error**: Displays usage instructions if the incorrect number of arguments are provided.

## Examples

### Input Text
```text
Flight departure from #LHR (##EGLL) is scheduled for D(2024-10-12T14:30Z) at T12(2024-10-12T14:30Z).
Arrival at #JFK will be at T24(2024-10-12T20:45-05:00).
```

### Output Text
```text
Flight departure from London Heathrow Airport (EGLL) is scheduled for 12 Oct 2024 at 02:30PM (+00:00).
Arrival at John F. Kennedy International Airport will be at 20:45 (-05:00).
```