package otp

import "math/big"

// bigMillion bounds Generate to six digits (000000-999999).
var bigMillion = big.NewInt(1_000_000)
