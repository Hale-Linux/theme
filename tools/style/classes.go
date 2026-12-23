package style

import (
	"github.com/Hale-Linux/theme/tools/scheme"
	"github.com/Hale-Linux/theme/tools/tokens"
)

// Class is a colour class of KSvg with the colour it has at night, for programs that show the files
// without a colour scheme.
type Class struct {
	Name  string
	Color tokens.Color
}

// Classes lists the classes this style uses, all of them known to KSvg (enum StyleSheetColor).
func Classes(s scheme.Scheme) []Class {
	return []Class{
		{"Text", s.Window.Text},
		{"Background", s.Window.Background},
		{"NeutralText", s.Window.Notice},
		{"TooltipBackground", s.Tooltip.Background},
		{"TooltipHover", s.Tooltip.Hover},
		{"ViewHover", s.View.Hover},
		{"ViewFocus", s.View.Focus},
	}
}

// The inks. Night and day differ only in the colours behind the classes, so one opacity has to serve
// both; the values sit between the two hairlines and borders of the tokens.
var (
	ink      = Paint{"Text", 1}
	inkSoft  = Paint{"Text", 0.62}
	border   = Paint{"Text", 0.34}
	hairline = Paint{"Text", 0.14}
	block    = Paint{"Text", 0.08} // a button, a hovered row
	blockMid = Paint{"Text", 0.13}
	sheet    = Paint{"TooltipBackground", 1}
	chosen   = Paint{"ViewHover", 0.26} // the token "selection": bronze at 26 percent
	focus    = Paint{"ViewFocus", 1}
	ring     = Paint{"TooltipHover", 1} // the scheme keeps the ring's colour there
	notice   = Paint{"NeutralText", 1}
	clear    = Paint{"Text", 0}
)
