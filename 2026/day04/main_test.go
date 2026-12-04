package main

import (
	"strings"
	"testing"
)

func TestPart1Examples(t *testing.T) {
	tests := []struct {
		barcode string
		want    int
	}{
		{"rgbrgbrgbr", 3},
		{"?rv", 2},
		{"o??v???y", 5},
		{"??bg?v??", 4},
		{"??b?????", 1},
		{"???", 1},
	}

	var barcodes []string
	for _, tt := range tests {
		barcodes = append(barcodes, tt.barcode)
		t.Run(tt.barcode, func(t *testing.T) {
			if got := part1(tt.barcode); got != tt.want {
				t.Errorf("part1(%q) = %d, want %d", tt.barcode, got, tt.want)
			}
		})
	}

	if got := part1(strings.Join(barcodes, "\n")); got != 16 {
		t.Errorf("part1(full example) = %d, want 16", got)
	}
}
