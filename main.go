package main

import (
	"bufio"
	"bytes"
	"errors"
	"fmt"
	"io"
	"os"
	"strings"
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

	// --- Этап 2: Проверка ErrQuote ---
	quoteCount := strings.Count(p.lastLine, "\"")
	if quoteCount%2 != 0 {
		p.fields = nil // Очистка полей при ошибке
		return "", ErrQuote
	}

	// --- Этап 2: Парсинг полей ---
	p.fields = p.parseFields(p.lastLine)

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

// --- Этап 2: Новая вспомогательная функция для парсинга полей ---
// parseFields: Разбивает строку на поля, обрабатывая кавычки и запятые.
func (p *BasicCSVParser) parseFields(line string) []string {
	var fields []string
	var currentField strings.Builder
	inQuotes := false

	for i := 0; i < len(line); i++ {
		char := line[i]

		if char == '"' {
			// Проверяем на экранированную кавычку ("") внутри поля в кавычках
			if i+1 < len(line) && line[i+1] == '"' && inQuotes {
				currentField.WriteByte('"')
				i++ // Пропускаем вторую кавычку
			} else {
				inQuotes = !inQuotes // Вход/выход из состояния кавычек
			}
		} else if char == ',' && !inQuotes {
			// Нашли разделитель вне кавычек
			fields = append(fields, currentField.String())
			currentField.Reset()
		} else {
			// Обычный символ или запятая внутри кавычек
			currentField.WriteByte(char)
		}
	}

	// Добавляем последнее поле
	fields = append(fields, currentField.String())

	return fields
}

// GetField: Заглушка (теперь использует p.fields)
func (p *BasicCSVParser) GetField(n int) (string, error) {
	if n < 0 || n >= len(p.fields) {
		return "", ErrFieldCount
	}
	// NOTE: На Этапе 3 нужно убедиться, что поле не включает окружающие кавычки.
	return p.fields[n], nil
}

// GetNumberOfFields: Заглушка (теперь использует p.fields)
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
			// Проверка на ErrQuote
			fmt.Printf("Error reading line %d: %v\n", lineNum, err)
			return
		}

		// Теперь можно тестировать GetNumberOfFields и GetField
		numFields := csvparser.GetNumberOfFields()
		firstField, _ := csvparser.GetField(0)

		fmt.Printf("СLine %d (Lenth: %d) | Fields: %d | First: \"%s\"\n", lineNum, len(line), numFields, firstField)
		lineNum++
	}
}
