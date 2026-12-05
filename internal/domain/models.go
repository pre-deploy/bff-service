package domain

import "errors"

var ErrNotFound = errors.New("entity not found")

type User struct {
	ID   int64
	Name string
}

type Balance struct {
	Amount   int64
	Currency string
}
