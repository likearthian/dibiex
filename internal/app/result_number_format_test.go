package app

import "testing"

func TestResultNumberFormat(t *testing.T) {
	for _, tt := range []struct {
		separators, places, value, want string
	}{
		{"", "", "1234.500", "1234.500"},
		{"1,234.56", "Original", "-1234567.500", "-1,234,567.500"},
		{"1.234,56", "2", "-9007199254740993.125", "-9.007.199.254.740.993,13"},
		{"1 234,56", "0", "999.5", "1 000"},
		{"1234,56", "3", "1.2e-2", "0,012"},
		{"1,234.56", "2", "18446744073709551615", "18,446,744,073,709,551,615.00"},
		{"1,234.56", "2", "NULL", "NULL"},
		{"1,234.56", "2", "+Inf", "+Inf"},
		{"1,234.56", "2", "1e999999", "1e999999"},
		{"invalid", "-1", "1234.500", "1234.500"},
	} {
		prefs := resultPreferences{NumberSeparators: tt.separators, DecimalPlaces: tt.places}
		if got := prefs.numberFormat().format(tt.value); got != tt.want {
			t.Errorf("format %q with %q and %q = %q, want %q", tt.value, tt.separators, tt.places, got, tt.want)
		}
	}
}
