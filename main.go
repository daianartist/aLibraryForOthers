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

	lineNum := 1
	fmt.Println("--- Start reading ---")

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

		fieldCount := csvparser.GetNumberOfFields()

		fmt.Printf("Line %d: \"%s\"\n", lineNum, line)
		fmt.Printf("Fields: %d\n", fieldCount)

		for i := 0; i < fieldCount; i++ {
			val, err := csvparser.GetField(i)
			if err != nil {
				fmt.Printf("  Field %d ERROR: %v\n", i+1, err)
				return
			}
			fmt.Printf("  Field %d: %s\n", i+1, val)
		}

		fmt.Println()
		lineNum++
	}

	fmt.Printf("Final check: fields after EOF = %d\n", csvparser.GetNumberOfFields())
}
