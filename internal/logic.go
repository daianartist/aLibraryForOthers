package internal

import (
	"bufio"
	"bytes"
	"io"
	"strings"
)

// Структура реализации
type BasicCSVParser struct {
	lastLine   string
	fields     []string
	eofReached bool
}

// Конструктор
func NewCSVParser() CSVParser {
	return &BasicCSVParser{
		fields: make([]string, 0),
	}
}

// ReadLine: Чтение строки до разделителя, проверка ErrQuote и вызов парсинга полей.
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
		segment, err := br.ReadBytes('\n')
		if len(segment) > 0 {
			lineBuffer.Write(segment)
		}

		if err == nil {
			break // Нашли \n
		}
		if err == io.EOF {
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

	// Этап 2: Проверка ErrQuote
	quoteCount := strings.Count(p.lastLine, "\"")
	if quoteCount%2 != 0 {
		p.fields = nil // Очистка полей при ошибке
		return "", ErrQuote
	}

	// Этап 2: Парсинг полей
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
			if i+1 < len(line) && line[i+1] == '"' && inQuotes {
				currentField.WriteByte('"')
				i++
			} else {
				inQuotes = !inQuotes
			}
		} else if char == ',' && !inQuotes {
			fields = append(fields, currentField.String())
			currentField.Reset()
		} else {
			currentField.WriteByte(char)
		}
	}

	fields = append(fields, currentField.String())

	// Корректная обработка полностью пустых строк
	if len(fields) == 1 && fields[0] == "" && strings.TrimSpace(line) == "" {
		return []string{}
	}

	return fields
}

// GetField: Возвращает n-е поле.
func (p *BasicCSVParser) GetField(n int) (string, error) {
	if n < 0 || n >= len(p.fields) {
		return "", ErrFieldCount
	}
	return p.fields[n], nil
}

// GetNumberOfFields: Возвращает количество полей.
func (p *BasicCSVParser) GetNumberOfFields() int {
	return len(p.fields)
}
