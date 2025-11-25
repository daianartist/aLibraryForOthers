package main

import (
	"bufio"
	"bytes"
	"errors"
	"fmt"
	"io"
	"os"
)

// 1. Глобальные ошибки
var (
	ErrQuote      = errors.New("excess or missing \" in quoted-field")
	ErrFieldCount = errors.New("wrong number of fields")
)

// 2. Интерфейс
type CSVParser interface {
	ReadLine(r io.Reader) (string, error)
	GetField(n int) (string, error)
	GetNumberOfFields() int
}

// 3. Структура реализации
type BasicCSVParser struct {
	lastLine   string
	fields     []string
	eofReached bool
}

// 4. Конструктор
func NewCSVParser() CSVParser {
	return &BasicCSVParser{
		fields: make([]string, 0),
	}
}

// ReadLine: Чтение строки до разделителя (\n, \r\n, \r)
func (p *BasicCSVParser) ReadLine(r io.Reader) (string, error) {
	if p.eofReached {
		return "", io.EOF
	}

	// Используем bufio.Reader для буферизированного чтения
	br, ok := r.(*bufio.Reader)
	if !ok {
		br = bufio.NewReader(r)
	}

	var lineBuffer bytes.Buffer
	for {
		// Читаем до символа новой строки
		segment, err := br.ReadBytes('\n')
		if len(segment) > 0 {
			lineBuffer.Write(segment)
		}

		if err == nil {
			break // Нашли \n
		}
		if err == io.EOF {
			// Обработка EOF: если что-то прочитали, это последняя строка
			if lineBuffer.Len() > 0 {
				break
			}
			p.eofReached = true
			return "", io.EOF
		}
		return "", err
	}

	rawLine := lineBuffer.String()
	p.lastLine = p.trimTerminator(rawLine)

	p.fields = nil

	return p.lastLine, nil
}

// Вспомогательная функция для удаления терминатора строки
func (p *BasicCSVParser) trimTerminator(line string) string {
	length := len(line)
	if length == 0 {
		return line
	}

	if line[length-1] == '\n' {
		length--
	}

	if length > 0 && line[length-1] == '\r' {
		length--
	}
	return line[:length]
}

// GetField: Заглушка
func (p *BasicCSVParser) GetField(n int) (string, error) {
	if n < 0 || n >= len(p.fields) {
		return "", ErrFieldCount
	}
	return p.fields[n], nil
}

// GetNumberOfFields: Заглушка
func (p *BasicCSVParser) GetNumberOfFields() int {
	return len(p.fields)
}

func main() {
	file, err := os.Open("example.csv")
	if err != nil {
		fmt.Println("Error opening file:", err)
		return
	}
	defer file.Close()

	var csvparser CSVParser = NewCSVParser()

	fmt.Println("--- Start reading line ---")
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

		fmt.Printf("СLine %d (Lenth: %d): \"%s\"\n", lineNum, len(line), line)
		lineNum++
	}
}
