package domain

import "errors"

var (
	ErrPokemonNotFound  = errors.New("pokemon not found")
	ErrNoFieldsToUpdate = errors.New("no fields to update")
	ErrInvalidName      = errors.New("invalid name")
	ErrInvalidType      = errors.New("invalid type")
	ErrInvalidURL       = errors.New("invalid url")
)
