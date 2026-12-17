package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
	"time"
)

func main() {
	reader := bufio.NewReader(os.Stdin)

	_, err := readEmployeeID(reader)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}

	timeIn := time.Now()
	fmt.Printf("Time in: %s\n", timeIn.Format("03:04 PM"))

	fmt.Print("\nPress Enter to time out...")
	_, err = reader.ReadString('\n')
	if err != nil {
		fmt.Fprintln(os.Stderr, "could not continue:", err)
		os.Exit(1)
	}

	timeOut := time.Now()

	if timeOut.Before(timeIn) {
		timeOut = timeOut.Add(24 * time.Hour)
	}

	workStart := timeIn
	fixedStart := time.Date(
		timeIn.Year(), timeIn.Month(), timeIn.Day(),
		8, 0, 0, 0, timeIn.Location(),
	)
	if workStart.Before(fixedStart) {
		workStart = fixedStart
	}

	fixedEnd := time.Date(
		timeOut.Year(), timeOut.Month(), timeOut.Day(),
		17, 0, 0, 0, timeOut.Location(),
	)
	if timeOut.After(fixedEnd) {
		timeOut = fixedEnd
	}

	workDuration := timeOut.Sub(workStart)
	lunchBreak := time.Hour
	if workDuration <= 4*time.Hour {
		lunchBreak = 0
	}

	worked := workDuration - lunchBreak
	if worked < 0 {
		fmt.Fprintln(os.Stderr, "TIME between clock-in and clock-out must be at least 1 hour to account for lunch.")
		os.Exit(1)
	}

	hours := int(worked / time.Hour)
	minutes := int(worked % time.Hour / time.Minute)

	fmt.Printf("Time in:   %s\n", timeIn.Format("03:04 PM"))
	fmt.Printf("Time out:  %s\n", timeOut.Format("03:04 PM"))
	if lunchBreak == 0 {
		fmt.Println("Lunch break: None")
	} else {
		fmt.Println("Lunch break: 1 hour")
	}
	fmt.Printf("Time working (after lunch): %d hours and %d minutes\n", hours, minutes)
}

func readEmployeeID(reader *bufio.Reader) (string, error) {
	for {
		fmt.Print("Employee ID: ")
		input, err := reader.ReadString('\n')
		if err != nil && len(input) == 0 {
			return "", fmt.Errorf("could not read EMPLOYEE ID: %w", err)
		}

		employeeID := strings.TrimSpace(input)
		if employeeID != "" {
			return employeeID, nil
		}

		fmt.Println("Employee id cannot be empty.")
	}
}
