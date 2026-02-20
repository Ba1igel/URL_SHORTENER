package service

import "testing"

func TestBase62Encode(t *testing.T) {
	tests := []struct {
		name     string
		input    int
		expected string
	}{
		{"Zero value", 0, "0"},
		{"Small number", 10, "a"},
		{"Boundary value", 61, "Z"},
		{"Large number", 12345, "3d7"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := base62Encode(tt.input)
			if result != tt.expected {
				t.Errorf("base62Encode(%d) = %s; want %s", tt.input, result, tt.expected)
			}
		})
	}
}
