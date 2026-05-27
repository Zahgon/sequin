package main

import (
	"bytes"
	"context"
	"os"

	"github.com/charmbracelet/colorprofile"
	"github.com/charmbracelet/fang"
	"github.com/charmbracelet/x/ansi/parser"
	"github.com/spf13/cobra"
)

const (
	markerShift   = parser.PrefixShift
	intermedShift = parser.IntermedShift
	unknown       = "Unknown"
)

var (
	buf bytes.Buffer
	raw bool
)

func main() {
	if err := fang.Execute(context.Background(), cmd(), fang.WithoutCompletions()); err != nil {
		os.Exit(1)
	}
}

func cmd() *cobra.Command { _ = "STUB: not implemented"; return nil }

func process(w *colorprofile.Writer, in []byte) error { _ = "STUB: not implemented"; return nil }

// Trim introducers and terminators
// CSI

// DCS

// OSC

// BEL

// Remove only if not a literal bell

// SOS

// PM

// APC

// ESC

// Remove only if not a standalone ESC

// ST

// Remove only if accompanied by a sequence introducer

// For sequences with own handlers print only the kind and the sequence.
// Explanation will be provided by handlers themselves:

//nolint: godox
// TODO: Kitty graphics.

// just an ESC

// control code

// Text

var ctrlCodes = map[byte]string{
	// C0
	0:  "Null",
	1:  "Start of heading",
	2:  "Start of text",
	3:  "End of text",
	4:  "End of transmission",
	5:  "Enquiry",
	6:  "Acknowledge",
	7:  "Bell",
	8:  "Backspace",
	9:  "Horizontal tab",
	10: "Line feed",
	11: "Vertical tab",
	12: "Form feed",
	13: "Carriage return",
	14: "Shift out",
	15: "Shift in",
	16: "Data link escape",
	17: "Device control 1",
	18: "Device control 2",
	19: "Device control 3",
	20: "Device control 4",
	21: "Negative acknowledge",
	22: "Synchronous idle",
	23: "End of transmission block",
	24: "Cancel",
	25: "End of medium",
	26: "Substitute",
	27: "Escape",
	28: "File separator",
	29: "Group separator",
	30: "Record separator",
	31: "Unit separator",

	// RFC 20, section 4.1 "Control Characters" includes DEL with the note:
	// "In the strict sense, DEL is not a control character."
	127: "Delete",

	// C1
	0x80: "Padding character",
	0x81: "High octet preset",
	0x82: "Break permitted here",
	0x83: "No break here",
	0x84: "Index",
	0x85: "Next line",
	0x86: "Start of selected area",
	0x87: "End of selected area",
	0x88: "Character tabulation set",
	0x89: "Character tabulation with justification",
	0x8a: "Line tabulation set",
	0x8b: "Partial line forward",
	0x8c: "Partial line backward",
	0x8d: "Reverse line feed",
	0x8e: "Single shift 2",
	0x8f: "Single shift 3",
	0x90: "Device control string",
	0x91: "Private use 1",
	0x92: "Private use 2",
	0x93: "Set transmit state",
	0x94: "Cancel character",
	0x95: "Message waiting",
	0x96: "Start of guarded area",
	0x97: "End of guarded area",
	0x98: "Start of string",
	0x99: "Single graphic character introducer",
	0x9a: "Single character introducer",
	0x9b: "Control sequence introducer",
	0x9c: "String terminator",
	0x9d: "Operating system command",
	0x9e: "Privacy message",
	0x9f: "Application program command",
}
