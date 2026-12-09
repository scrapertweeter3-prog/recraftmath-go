package recraftmath

import "errors"

// ErrNegativeOutlay is returned when a price is negative.
var ErrNegativeOutlay = errors.New("recraftmath: negative outlay")

// ErrZeroInterval is returned when a rebuild or replacement interval is zero
// or negative.
var ErrZeroInterval = errors.New("recraftmath: interval must be positive")

// ErrZeroHorizon is returned when the ownership horizon is zero or negative.
var ErrZeroHorizon = errors.New("recraftmath: horizon must be positive")
