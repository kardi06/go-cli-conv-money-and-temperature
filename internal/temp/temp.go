package temp

import (
	"fmt"
	"strings"
)

type Scale string

const (
	C Scale = "C"
	F Scale = "F"
	K Scale = "K"
)

func ParseScale(s string) (Scale, error) {
	up := strings.ToUpper(strings.TrimSpace(s))
	switch Scale(up) {
	case C, F, K:
		return Scale(up), nil
	default:
		return "", fmt.Errorf("invalid scale: %q (use C|F|K)", s)
	}
}

func Convert(from, to Scale, v float64) (float64, error) {
	// normalize to Kelvin
	var kelvin float64
	switch from {
	case C:
		kelvin = v + 273.15
	case F:
		kelvin = (v-32)*5.0/9.0 + 273.15
	case K:
		kelvin = v
	default:
		return 0, fmt.Errorf("unsupported from scale %q", from)
	}

	// physical sanity check
	if kelvin < 0 {
		return 0, fmt.Errorf("value below absolute zero")
	}

	// convert from Kelvin
	switch to {
	case C:
		return kelvin - 273.15, nil
	case F:
		return (kelvin-273.15)*9.0/5.0 + 32, nil
	case K:
		return kelvin, nil
	default:
		return 0, fmt.Errorf("unsupported to scale %q", to)
	}
}
