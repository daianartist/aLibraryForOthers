package main

import (
	"a-library-for-others/internal"
	"fmt"
	"io"
	"os"
)

func main() {
	file, err := os.Open("example.csv")
	if err != nil {
		fmt.Println("Error opening file:", err)
		return
	}
	defer file.Close()

	csvparser := internal.NewCSVParser()

	fmt.Println("--- Start reading ---")
	lineNum := 1

	for {
		line, err := csvparser.ReadLine(file)
		if err != nil {
			if err == io.EOF {
				fmt.Println("--- End of file ---")
				break
			}
			fmt.Printf("Error reading line %d: %v\n", lineNum, err)
			return
		}

		count := csvparser.GetNumberOfFields()

		if count > 0 || len(line) > 0 {
			first, err := csvparser.GetField(0)
			if err != nil {
				fmt.Printf("Line %d | Err: %v\n", lineNum, err)
			}
			fmt.Printf("Line %d | Fields: %d | First: \"%s\"\n", lineNum, count, first)
		}

		lineNum++
	}

	fmt.Printf("Final check: fields after EOF = %d\n", csvparser.GetNumberOfFields())
}
