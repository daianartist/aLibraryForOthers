package internal

import (
	"errors"
	"io"
)

// CSVParser определяет обязательные методы для реализации CSV-парсера.
type CSVParser interface {
	ReadLine(r io.Reader) (string, error)
	GetField(n int) (string, error)
	GetNumberOfFields() int
}

// Глобальные ошибки
var (
	ErrQuote      = errors.New("excess or missing \" in quoted-field")
	ErrFieldCount = errors.New("wrong number of fields")
)
