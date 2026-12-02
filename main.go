package main

import (
	"bufio"
	"fmt"
	"math"
	"math/rand"
	"time"

	//"math/rand"
	"os"
	"sort"
	"strconv"
	"strings"
	//"time"
)

// Opening a file and reads numbers from it
func readData(filename string) ([]float64, error) {
	file, err := os.Open(filename)
	if err != nil {
		return nil, err
	}
	// Cleanup
	defer file.Close()
	// Initialize an empty slice to store the numbers from that file
	var data []float64
	// Reading the file line by line
	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		// Get the current line and remove whitespaces
		line := strings.TrimSpace(scanner.Text())
		if line == "" {
			continue
		}
		// Convert the line string to a number
		value, err := strconv.ParseFloat(line, 64)
		if err != nil {
			return nil, fmt.Errorf("invalid number: %s", line)
		}
		// Add the parsed number to the data slice
		data = append(data, value)
	}
	// Check errors occurring during the scan
	if err := scanner.Err(); err != nil {
		return nil, err
	}
	// Return the collected datas
	return data, nil
}

// Calculate the mean of a slice of numbers
func calculateAverage(data []float64) float64 {
	if len(data) == 0 {
		return 0
	}
	sum := 0.0
	// Loop through each value and add it to the sum
	for _, value := range data {
		sum += value
	}
	// Return the average
	return sum / float64(len(data))
}

// Calculate the middle value (returns the middle value for odd-length & returns the average of the two middle values for even-length)
func calculateMedian(data []float64) float64 {
	if len(data) == 0 {
		return 0
	}
	// Create a new slice with the same length as the original data
	sorted := make([]float64, len(data))
	// Make a copy of all values from data into sorted
	copy(sorted, data)
	// Sort the copied values in ascending order
	sort.Float64s(sorted)
	n := len(sorted)
	// Check if the length is odd then return the middle element
	if n%2 == 1 {
		return sorted[n/2]
	}
	// Return the average of the two middle elements for even length
	return (sorted[n/2-1] + sorted[n/2]) / 2
}

// Calculate the data's spread out from the average
func calculateVariance(data []float64) float64 {
	if len(data) == 0 {
		return 0
	}
	// Calculate the average of the data
	average := calculateAverage(data)
	// Initialize sum to 0 for accumulating squared differences
	sum := 0.0
	// Loop through each value
	for _, value := range data {
		sum += (value - average) * (value - average)
	}
	// Return variance (sum of squared differences divided by count)
	return sum / float64(len(data))
}

// Calculate the square root of variance
func calculateStandardDeviation(data []float64) float64 {
	variance := calculateVariance(data)
	return math.Sqrt(variance)
}

func main() {
	// Check if a filename argument was provided
	if len(os.Args) < 2 {
		// Display usage instructions if no argument provided
		fmt.Println("Usage: go run main.go <filename.txt> <count of numbers to generate> [<max value of each number>]")
		return
	}
	// Parse the count argument (number of random numbers to generate)
	var count int
	_, err := fmt.Sscanf(os.Args[2], "%d", &count)
	if err != nil || count <= 0 {
		fmt.Println("Error: count must be a positive integer")
		return
	}
	// Parse the optional max argument (default is 999)
	maxValue := 999
	if len(os.Args) > 3 {
		_, err := fmt.Sscanf(os.Args[3], "%d", &maxValue)
		if err != nil || maxValue <= 0 {
			fmt.Println("Error: max must be a positive integer")
			return
		}
	}
	// Initialize the random number generator with current time for different results each run
	var rSource *rand.Rand
	rSource = rand.New(rand.NewSource(time.Now().UnixNano()))
	// Open or create the file for writing
	file, err := os.Create(os.Args[1])
	if err != nil {
		fmt.Println("Error creating file:", err)
		return
	}
	// Ensure the file is closed when the function exits
	defer file.Close()
	// Generate random numbers and write them to the file
	for i := 0; i < count; i++ {
		// Generate a random number between 0 and maxValue
		randomNum := rSource.Intn(maxValue)
		// Write the number followed by a newline to the file
		_, err := fmt.Fprintf(file, "%d\n", randomNum)
		if err != nil {
			fmt.Println("Error writing to file:", err)
			return
		}
	}
	// Get the filename from command-line arguments
	filename := os.Args[1]
	// Read data from the file
	data, err := readData(filename)
	if err != nil {
		fmt.Printf("Error reading file: %v\n", err)
		return
	}
	// Verify that the data slice is not empty
	if len(data) == 0 {
		// Print error and exit if no data was found
		fmt.Println("Error: No data found in file")
		return
	}
	// Calculate all stats
	average := calculateAverage(data)
	median := calculateMedian(data)
	variance := calculateVariance(data)
	stdDev := calculateStandardDeviation(data)
	// Print results as rounded integers
	fmt.Printf("Average: %d\n", int(math.Round(average)))
	fmt.Printf("Median: %d\n", int(math.Round(median)))
	fmt.Printf("Variance: %d\n", int(math.Round(variance)))
	fmt.Printf("Standard Deviation: %d\n", int(math.Round(stdDev)))
}
