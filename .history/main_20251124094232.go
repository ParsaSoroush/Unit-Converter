package main

import (
	"fmt"
	"html/template"
	"net/http"
	"strconv"
	"strings"
)

type PageData struct {
	Nav          string
	ShowResult   bool
	Result       string
	ErrorMessage string
}

func main() {
	http.HandleFunc("/", handler)
	fmt.Println("Server started at http://localhost:8080")
	http.ListenAndServe(":8080", nil)
}

func handler(w http.ResponseWriter, r *http.Request) {
	data := PageData{}
	if r.Method == http.MethodPost {
		nav := r.FormValue("nav")
		data.Nav = nav

		var valueStr, fromUnit, toUnit string
		var result float64
		var err error

		switch nav {
		case "Length":
			valueStr = r.FormValue("length_value")
			fromUnit = r.FormValue("length_from_unit")
			toUnit = r.FormValue("length_to_unit")
			result, err = convertLength(valueStr, fromUnit, toUnit)
		case "Weight":
			valueStr = r.FormValue("weight_value")
			fromUnit = r.FormValue("weight_from_unit")
			toUnit = r.FormValue("weight_to_unit")
			result, err = convertWeight(valueStr, fromUnit, toUnit)
		case "Temperature":
			valueStr = r.FormValue("temperature_value")
			fromUnit = r.FormValue("temperature_from_unit")
			toUnit = r.FormValue("temperature_to_unit")
			result, err = convertTemperature(valueStr, fromUnit, toUnit)
		default:
			data.ErrorMessage = "Invalid section"
		}

		if err != nil {
			data.ErrorMessage = err.Error()
		} else {
			data.Result = fmt.Sprintf("%.4f", result)
			data.ShowResult = true
		}
	}

	tmpl := template.Must(template.ParseFiles("index.html"))
	tmpl.Execute(w, data)
}

// Length conversions
func convertLength(valueStr, from, to string) (float64, error) {
	v, err := strconv.ParseFloat(valueStr, 64)
	if err != nil {
		return 0, fmt.Errorf("invalid number")
	}
	from = strings.ToLower(from)
	to = strings.ToLower(to)

	switch from {
	case "millimeter":
		if to == "centimeter" {
			return v / 10, nil
		}
	case "centimeter":
		if to == "meter" {
			return v / 100, nil
		}
	case "meter":
		if to == "kilometer" {
			return v / 1000, nil
		}
	case "inch":
		if to == "foot" {
			return v / 12, nil
		}
	case "foot":
		if to == "yard" {
			return v / 3, nil
		}
	case "yard":
		if to == "mile" {
			return v / 1760, nil
		}
	}
	return 0, fmt.Errorf("unsupported conversion")
}

// Weight conversions
func convertWeight(valueStr, from, to string) (float64, error) {
	v, err := strconv.ParseFloat(valueStr, 64)
	if err != nil {
		return 0, fmt.Errorf("invalid number")
	}
	from = strings.ToLower(from)
	to = strings.ToLower(to)

	switch from {
	case "milligram":
		if to == "gram" {
			return v / 1000, nil
		}
	case "gram":
		if to == "kilogram" {
			return v / 1000, nil
		}
	case "kilogram":
		if to == "ounce" {
			return v * 35.274, nil
		}
	case "ounce":
		if to == "pound" {
			return v / 16, nil
		}
	}
	return 0, fmt.Errorf("unsupported conversion")
}

// Temperature conversions
func convertTemperature(valueStr, from, to string) (float64, error) {
	v, err := strconv.ParseFloat(valueStr, 64)
	if err != nil {
		return 0, fmt.Errorf("invalid number")
	}
	from = strings.ToLower(from)
	to = strings.ToLower(to)

	switch from {
	case "celsius":
		if to == "fahrenheit" {
			return (v*9/5 + 32), nil
		} else if to == "kelvin" {
			return v + 273.15, nil
		}
	case "fahrenheit":
		if to == "kelvin" {
			return (v-32)*5/9 + 273.15, nil
		}
	}
	return 0, fmt.Errorf("unsupported conversion")
}
