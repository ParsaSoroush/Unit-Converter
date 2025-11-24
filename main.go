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
	Value        string
	From         string
	To           string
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

		valueStr := r.FormValue("value")
		fromUnit := r.FormValue("from")
		toUnit := r.FormValue("to")

		data.Value = valueStr
		data.From = fromUnit
		data.To = toUnit

		var result float64
		var err error

		switch nav {
		case "Length":
			result, err = convertLength(valueStr, fromUnit, toUnit)
		case "Weight":
			result, err = convertWeight(valueStr, fromUnit, toUnit)
		case "Temperature":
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

func convertLength(valueStr, from, to string) (float64, error) {
	v, err := strconv.ParseFloat(valueStr, 64)
	if err != nil {
		return 0, fmt.Errorf("invalid number")
	}

	// Values are in meters
	units := map[string]float64{
		"mm":   0.001,
		"cm":   0.01,
		"m":    1,
		"km":   1000,
		"in":   0.0254,   // inch
		"ft":   0.3048,   // foot
		"yd":   0.9144,   // yard
		"mile": 1609.34,  // mile
	}

	from = strings.ToLower(from)
	to = strings.ToLower(to)

	f, ok1 := units[from]
	t, ok2 := units[to]

	if !ok1 || !ok2 {
		return 0, fmt.Errorf("invalid unit")
	}

	meters := v * f
	return meters / t, nil
}


func convertWeight(valueStr, from, to string) (float64, error) {
	v, err := strconv.ParseFloat(valueStr, 64)
	if err != nil {
		return 0, fmt.Errorf("invalid number")
	}

	units := map[string]float64{
		"mg": 0.001,
		"g":  1,
		"kg": 1000,
		"lb": 453.592,
		"oz": 28.3495,
	}

	from = strings.ToLower(from)
	to = strings.ToLower(to)

	f, ok1 := units[from]
	t, ok2 := units[to]

	if !ok1 || !ok2 {
		return 0, fmt.Errorf("invalid unit")
	}

	grams := v * f
	return grams / t, nil
}

func convertTemperature(valueStr, from, to string) (float64, error) {
	v, err := strconv.ParseFloat(valueStr, 64)
	if err != nil {
		return 0, fmt.Errorf("invalid number")
	}

	from = strings.ToLower(from)
	to = strings.ToLower(to)

	switch from + "_" + to {
	case "c_f":
		return v*9/5 + 32, nil
	case "c_k":
		return v + 273.15, nil
	case "f_c":
		return (v - 32) * 5 / 9, nil
	case "f_k":
		return (v-32)*5/9 + 273.15, nil
	case "k_c":
		return v - 273.15, nil
	case "k_f":
		return (v-273.15)*9/5 + 32, nil
	}
	return 0, fmt.Errorf("unsupported conversion")
}
