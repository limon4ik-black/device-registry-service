package domain

import "time"

type ParseError struct {
	ID        string
	FileName  string
	Line      int
	ErrorMsg  string
	CreatedAt time.Time
}
