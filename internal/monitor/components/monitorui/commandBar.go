package monitorui

import (
	ui "github.com/gizak/termui/v3"
	"github.com/gizak/termui/v3/widgets"
)

func GetCommandBar() *widgets.Paragraph {
	// Required Header
	commandBar := widgets.NewParagraph()
	commandBar.Text = ""
	commandBar.Title = " Command "
	commandBar.BorderLeft = false
	commandBar.BorderRight = false
	commandBar.BorderStyle.Fg = ui.ColorWhite
	commandBar.PaddingLeft = -1

	return commandBar
}
