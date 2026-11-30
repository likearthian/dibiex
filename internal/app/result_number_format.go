package app

import (
	"math/big"
	"regexp"
	"slices"
	"strconv"
	"strings"
)

var resultNumberSeparators = []string{"1234.56", "1,234.56", "1.234,56", "1 234.56", "1 234,56", "1234,56"}
var resultDecimalPlaces = []string{"Original", "0", "1", "2", "3", "4", "5", "6", "7", "8", "9", "10", "11", "12", "13", "14", "15", "16", "17", "18", "19", "20"}

type resultNumberFormat struct {
	grouping string
	decimal  string
	places   int
}

func (p *resultPreferences) normalizeNumberFormat() {
	if !slices.Contains(resultNumberSeparators, p.NumberSeparators) {
		p.NumberSeparators = resultNumberSeparators[0]
	}
	if !slices.Contains(resultDecimalPlaces, p.DecimalPlaces) {
		p.DecimalPlaces = resultDecimalPlaces[0]
	}
}

func (p resultPreferences) numberFormat() resultNumberFormat {
	p.normalizeNumberFormat()
	format := resultNumberFormat{decimal: ".", places: -1}
	example := p.NumberSeparators
	if len(example) == len("1,234.56") {
		format.grouping = example[1:2]
	}
	format.decimal = example[len(example)-3 : len(example)-2]
	if places, err := strconv.Atoi(p.DecimalPlaces); err == nil {
		format.places = places
	}
	return format
}

var resultDecimalPattern = regexp.MustCompile(`^([+-]?)([0-9]+)(\.[0-9]+)?([eE][+-]?[0-9]{1,3})?$`)

func (f resultNumberFormat) format(value string) string {
	if (f.grouping == "" && f.decimal == "." && f.places < 0) || len(value) > 1024 {
		return value
	}
	parts := resultDecimalPattern.FindStringSubmatch(value)
	if parts == nil {
		return value
	}
	sign, integer, fraction, exponent := parts[1], parts[2], parts[3], parts[4]
	if f.places >= 0 {
		if fraction == "" {
			fraction = ".0"
		}
		// Round the decimal text directly to preserve precision for large SQL numerics.
		number, ok := new(big.Rat).SetString(sign + integer + fraction + exponent)
		if !ok {
			return value
		}
		rounded := number.FloatString(f.places)
		sign = ""
		if strings.HasPrefix(rounded, "-") {
			sign, rounded = "-", rounded[1:]
		}
		integer, fraction, _ = strings.Cut(rounded, ".")
		if fraction != "" {
			fraction = "." + fraction
		}
		exponent = ""
	}
	if f.grouping != "" && len(integer) > 3 {
		var grouped strings.Builder
		first := (len(integer)-1)%3 + 1
		grouped.WriteString(integer[:first])
		for i := first; i < len(integer); i += 3 {
			grouped.WriteString(f.grouping)
			grouped.WriteString(integer[i : i+3])
		}
		integer = grouped.String()
	}
	if fraction != "" {
		fraction = f.decimal + fraction[1:]
	}
	return sign + integer + fraction + exponent
}
