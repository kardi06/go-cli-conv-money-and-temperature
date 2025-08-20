package temp

func CtoF(c float64) float64 {
	return c*9/5 + 32
}

func FtoC(f float64) float64 {
	return (f - 32) * 5 / 9
}

func CtoK(c float64) float64 {
	return c + 273.15
}
