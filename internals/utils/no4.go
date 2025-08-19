package utils

import (
	"fmt"
)

func ConvertTemperature(value float64, from, to string) (float64, error) {

	var celsius float64
	switch from {
	case "c", "celcius":
		celsius = value
	case "r", "reamur":
		celsius = value * 5.0 / 4.0
	case "f", "fahrenheit":
		celsius = (value - 32) * 5.0 / 9.0
	case "k", "kelvin":
		celsius = value - 273.15
	default:
		return 0, fmt.Errorf("Satuan asal tidak dikenali: %s", from)
	}

	switch to {
	case "c", "celcius":
		return celsius, nil
	case "r", "reamur":
		return celsius * 4.0 / 5.0, nil
	case "f", "fahrenheit":
		return (celsius*9.0/5.0 + 32), nil
	case "k", "kelvin":
		return (celsius + 273.15), nil
	default:
		return 0, fmt.Errorf("Satuan tujuan tidak dikenali: %s", to)
	}
}
