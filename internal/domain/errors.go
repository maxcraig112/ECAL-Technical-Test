package domain

import "errors"

var (
	ErrNotFound = errors.New("data not found")

	ErrBrokerNotConnected = errors.New("broker not connected")
)
