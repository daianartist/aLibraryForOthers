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

	var csvparser internal.CSVParser = internal.NewCSVParser()

	fmt.Println("--- Start reading line and parsing ---")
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

		numFields := csvparser.GetNumberOfFields()
		firstField, errField := csvparser.GetField(0)

		if numFields > 0 || len(line) > 0 { // Избегаем логов для пустых строк
			if errField != nil {
				fmt.Printf("Error getting first field on line %d: %v\n", lineNum, errField)
			}
			fmt.Printf("Line %d | Fields: %d | First field: \"%s\"\n", lineNum, numFields, firstField)
		}

		lineNum++
	}

	// Тестирование поведения GetNumberOfFields после EOF
	fmt.Printf("Final check: Fields after EOF: %d\n", csvparser.GetNumberOfFields())
}
