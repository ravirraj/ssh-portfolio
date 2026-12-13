package arcade

import "github.com/ravirraj/tui-portfolio/internal/ui"

const (
	hudRows       = 1
	borderRows    = 2
	footerRows    = 1
	minVertSlack  = 1
	borderCols    = 2
	horizMargin   = 6
	vertChromePad = 6

	MinTermWidth  = MinFieldCols + borderCols                                       // 34
	MinTermHeight = MinFieldRows + hudRows + borderRows + footerRows + minVertSlack // 15
)

// PlayfieldLayout is the single authoritative layout calculation shared by
// the arcade model and renderer.
type PlayfieldLayout struct {
	TermWidth     int
	TermHeight    int
	MinTermWidth  int
	MinTermHeight int
	HUDRows       int
	BorderRows    int
	FooterRows    int
	BorderCols    int
	FieldCols     int
	FieldRows     int
	MaxFieldCols  int
	MaxFieldRows  int
	BoxWidth      int
	PadLeft       int
	CanFit        bool
}

// ComputeLayout computes authoritative playfield dimensions and fit status for termW x termH.
func ComputeLayout(termW, termH int) PlayfieldLayout {
	cols := ui.Clamp(termW-horizMargin, MinFieldCols, MaxFieldCols)
	rows := ui.Clamp(termH-vertChromePad, MinFieldRows, MaxFieldRows)
	boxW := cols + borderCols
	padLeft := max(0, (termW-boxW)/2)
	return PlayfieldLayout{
		TermWidth:     termW,
		TermHeight:    termH,
		MinTermWidth:  MinTermWidth,
		MinTermHeight: MinTermHeight,
		HUDRows:       hudRows,
		BorderRows:    borderRows,
		FooterRows:    footerRows,
		BorderCols:    borderCols,
		FieldCols:     cols,
		FieldRows:     rows,
		MaxFieldCols:  MaxFieldCols,
		MaxFieldRows:  MaxFieldRows,
		BoxWidth:      boxW,
		PadLeft:       padLeft,
		CanFit:        termW >= MinTermWidth && termH >= MinTermHeight,
	}
}
