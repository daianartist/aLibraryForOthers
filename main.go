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

// --- Методы реализации CSVParser ---

// ReadLine: Чтение строки до разделителя (\n, \r\n, \r), проверка ErrQuote и вызов парсинга полей.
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
			p.fields = nil // Сброс полей при достижении EOF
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

	// Корректная обработка полностью пустых строк (если они не считаются 1 полем)
	if len(fields) == 1 && fields[0] == "" && strings.TrimSpace(line) == "" {
		return []string{}
	}

	return fields
}

// GetField: Возвращает n-е поле (ФИНАЛЬНАЯ РЕАЛИЗАЦИЯ).
func (p *BasicCSVParser) GetField(n int) (string, error) {
	// Проверка диапазона: n < 0 или n за пределами количества полей
	if n < 0 || n >= len(p.fields) {
		return "", ErrFieldCount
	}
	return p.fields[n], nil
}

// GetNumberOfFields: Возвращает количество полей (ФИНАЛЬНАЯ РЕАЛИЗАЦИЯ).
func (p *BasicCSVParser) GetNumberOfFields() int {
	return len(p.fields)
}

// --- Точка входа в программу (для тестирования) ---

func main() {
	// Для запуска убедитесь, что в директории есть файл "example.csv"
	file, err := os.Open("example.csv")
	if err != nil {
		fmt.Println("Error opening file:", err)
		return
	}
	defer file.Close()

	var csvparser CSVParser = NewCSVParser()

	fmt.Println("--- Start reading line and parsing ---")
	lineNum := 1
	for {
		line, err := csvparser.ReadLine(file)
		if err != nil {
			if err == io.EOF {
				fmt.Println("--- End of file ---")
				break
			}
			// Проверка на ErrQuote или другие ошибки чтения
			fmt.Printf("Error reading line %d: %v\n", lineNum, err)

			// Показываем, что GetField/GetNumberOfFields ведут себя корректно после ошибки
			fmt.Printf("Fields after error: %d\n", csvparser.GetNumberOfFields())

			return
		}

		// Тестирование финального функционала
		numFields := csvparser.GetNumberOfFields()
		firstField, errField := csvparser.GetField(0)

		// Пропускаем вывод, если строка пуста и парсер вернул 0 полей
		if numFields > 0 || strings.TrimSpace(line) != "" {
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
