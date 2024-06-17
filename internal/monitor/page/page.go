package page

import (
	ui "github.com/gizak/termui/v3"
)

type Page interface {
	Update()
	StopUpdates()
	GetPageGrid() *ui.Grid
}
