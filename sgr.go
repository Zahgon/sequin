package main

import (
	"github.com/charmbracelet/x/ansi"
)

//nolint:mnd
func handleSgr(p *ansi.Parser) (string, error) {
	_ = "STUB: not implemented" //nolint:unparam
	return "", nil
}

//nolint: godox
// TODO: add more parameters and options

// Handle underline styles

var basicColors = map[int]string{
	0: "Black",
	1: "Red",
	2: "Green",
	3: "Yellow",
	4: "Blue",
	5: "Magenta",
	6: "Cyan",
	7: "White",
}

func getColorLabel(c ansi.Color) string { _ = "STUB: not implemented"; return "" }

//nolint:mnd

// First 16 colors are the same as ANSI
//nolint:mnd

func getColorType(c ansi.Color) string { _ = "STUB: not implemented"; return "" }

//nolint:mnd
func readColor(idxp *int, params ansi.Params) ansi.Color {
	_ = "STUB: not implemented"
	return *new(ansi.Color)
}

// we increment the index in the loop
