
# Statistical Analysis Tool 📊

A simple command-line tool written in Go that generates random numbers and calculates key statistical measures including mean, median, variance, and standard deviation.

## What It Does

This tool automates the process of:

1. **Generating random numbers** and saving them to a file
2. **Computing statistical metrics** including:
   - Average (mean)
   - Median (middle value)
   - Variance (spread from the mean)
   - Standard Deviation (square root of variance)

It's useful for quick statistical analysis, testing, or educational purposes.

## Installation

None

### Prerequisites

- Go 1.16 or higher installed on your system
- A terminal or command prompt

### Setup

Clone or download the project:

```bash
git clone https://zone01normandie.org/git/jmaugis/math-skills.git
cd math-skills
```

No external dependencies are required — the program only uses Go's standard library.

## Usage

Run the program with the following command:

```bash
go run main.go `filename` `count` [`max_value`]
```

### Arguments

|
 Argument
|
 Description
|
 Default
|
|
'----------'

|
'-------------'

|
'---------'

|
|
`filename`
|
 Name of the file with extention to write numbers (required) (ex.: data.txt)
|
 —
|
|
`count`
|
 Number of random values to generate (required)
|
 —
|
|
`max_value`
|
 Maximum value for random numbers (optional)
|
 999
|

### Examples

**Generate 100 random numbers (0–999):**

```bash
go run main.go data.txt 100
```

**Generate 50 random numbers (0–500):**

```bash
go run main.go data.txt 50 500
```

### Output

The program will:

1. Generate the specified number of random integers
2. Save them to `data.txt` (one number per line)
3. Calculate and display statistics:

```bash
Successfully generated 100 random numbers in data.txt
Average: 498
Median: 501
Variance: 83242
Standard Deviation: 288
```

All results are rounded to the nearest integer.

## How It Works

The tool operates in two steps:

1. **Data Generation**: Generates random integers in the range [0, max_value) and writes them to `data.txt`
2. **Statistical Analysis**: Reads the file and computes:
   - **Mean**: Sum of all values divided by count
   - **Median**: Middle value (or average of two middle values for even-length datasets)
   - **Variance**: Average of squared differences from the mean
   - **Standard Deviation**: Square root of variance

## Project Structure

```bash
.
├── main.go          # Entry point and main logic
├── README.md        # This file
└── data.txt         # Generated data file (created on first run)
```

## Error Handling

The program validates input and handles common errors gracefully:

- Invalid `count` values (non-positive integers)
- Invalid `max_value` arguments
- File read/write errors
- Invalid numbers in the data file

## License

This project is licensed under the MIT License. See the LICENSE file for details.

## Contributing

Contributions are welcome! Feel free to:

- Report bugs or issues
- Suggest improvements
- Submit pull requests

## Contact & Support

For questions or support, please open an issue on GitHub or contact the project maintainer.

---

**Created**: 2026  
**Language**: Go  
**Status**: Active ✅
