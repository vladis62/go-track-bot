package commandErrors

import "errors"

var (
	ErrUnknownCommand = errors.New("Sorry, I don't know such a command :(")
	ErrUnknownMessage = errors.New("Sorry, I didn't understand this message :(")
	ErrUnknownError   = errors.New("Sorry something went wrong :(Please try again later.")
)
