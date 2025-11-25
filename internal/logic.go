package internal

import (
	"bufio"
	"bytes"
	"io"
	"strings"
)

type BasicCSVParser struct {
	br       *bufio.Reader
	lastLine string
	fields   []string
	eof      bool
}

// Constructor
func NewCSVParser() CSVParser {
	return &BasicCSVParser{
		fields: make([]string, 0),
	}
}

func (p *BasicCSVParser) initReader(r io.Reader) {
	if p.br == nil {
		p.br = bufio.NewReader(r)
	}
}

func (p *BasicCSVParser) ReadLine(r io.Reader) (string, error) {
	if p.eof {
		return "", io.EOF
	}

	p.initReader(r)
	var buf bytes.Buffer

	for {
		chunk, err := p.br.ReadBytes('\n')
		if len(chunk) > 0 {
			buf.Write(chunk)
		}

		if err == nil {
			break
		}

		if err == io.EOF {
			if buf.Len() > 0 {
				break
			}
			p.eof = true
			return "", io.EOF
		}

		return "", err
	}

	raw := buf.String()
	line := trim(raw)
	p.lastLine = line

	// check quotes
	if !isValidQuotes(line) {
		p.fields = nil
		return "", ErrQuote
	}

	p.fields = parseCSVFields(line)

	return line, nil
}

func trim(s string) string {
	s = strings.TrimSuffix(s, "\n")
	s = strings.TrimSuffix(s, "\r")
	return s
}

// CSV quote validation
func isValidQuotes(s string) bool {
	in := false

	for i := 0; i < len(s); i++ {
		if s[i] == '"' {
			// escaped ""
			if i+1 < len(s) && s[i+1] == '"' {
				i++
				continue
			}
			in = !in
		}
	}

	return !in // quotes must close
}

func parseCSVFields(line string) []string {
	var f []string
	var cur strings.Builder
	in := false

	for i := 0; i < len(line); i++ {
		c := line[i]

		if c == '"' {
			if i+1 < len(line) && line[i+1] == '"' {
				cur.WriteByte('"')
				i++
			} else {
				in = !in
			}
			continue
		}

		if c == ',' && !in {
			f = append(f, cur.String())
			cur.Reset()
			continue
		}

		cur.WriteByte(c)
	}

	f = append(f, cur.String())
	return f
}

func (p *BasicCSVParser) GetField(n int) (string, error) {
	if n < 0 || n >= len(p.fields) {
		return "", ErrFieldCount
	}
	return p.fields[n], nil
}

func (p *BasicCSVParser) GetNumberOfFields() int {
	return len(p.fields)
}
