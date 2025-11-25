package internal

import (
	"errors"
	"io"
)

type CSVParser interface {
	ReadLine(r io.Reader) (string, error)
	GetField(n int) (string, error)
	GetNumberOfFields() int
}

var (
	ErrQuote      = errors.New(`excess or missing " in quoted-field`)
	ErrFieldCount = errors.New("wrong number of fields")
)
