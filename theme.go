package main

import (
	"image/color"

	"charm.land/lipgloss/v2"
)

type theme struct {
	IsRaw bool

	raw         lipgloss.Style
	kind        lipgloss.Style
	sequence    lipgloss.Style
	separator   lipgloss.Style
	text        lipgloss.Style
	error       lipgloss.Style
	explanation lipgloss.Style

	kindColors struct {
		apc, csi, ctrl, dcs, esc, osc, pm, sos, text color.Color
	}
}

func (t theme) kindStyle(kind string) lipgloss.Style {
	_ = "STUB: not implemented"
	return *new(lipgloss.Style)
}

//nolint:mnd
func charmTheme(hasDarkBG bool) (t theme) { _ = "STUB: not implemented"; return *new(theme) }

func base16Theme(_ bool) theme { _ = "STUB: not implemented"; return *new(theme) }
