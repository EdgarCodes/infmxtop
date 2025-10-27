package onstatpage

import (
	"strings"
	"time"

	"walmart/infmxtop/internal/informix/structs"
	"walmart/infmxtop/internal/monitor/components/monitorui"
	"walmart/infmxtop/internal/utils"

	ui "github.com/gizak/termui/v3"
	"github.com/gizak/termui/v3/widgets"
)

type OnstatPage struct {
	title       *widgets.Paragraph
	resultsList *widgets.List
	active      bool
	conn        *utils.WSClient
	commandBar  *widgets.Paragraph
}

func CreateOnstatPage(conn *utils.WSClient, commandBar *widgets.Paragraph, onstatCMD string, sessionID string) *OnstatPage {
	title := monitorui.GetHeader(true)
	onstatResult := structs.GetOnstatCMD(conn, onstatCMD, sessionID)

	lines := strings.Split(onstatResult.CMDResult, "\n")
	//lines := []string{"Test", "test 2"}

	resultsList := widgets.NewList()
	resultsList.Rows = lines
	resultsList.Border = false

	onstatPage := OnstatPage{
		title:       title,
		resultsList: resultsList,
		active:      false,
		conn:        conn,
		commandBar:  commandBar,
	}

	go func() {
		ticker := time.NewTicker(time.Second * 3)
		defer ticker.Stop() // Ensure the ticker is stopped when the goroutine exits
		for range ticker.C {
			if onstatPage.active {
				onstatPage.Update()
			} else {
				return
			}
		}
	}()

	return &onstatPage
}

func (self *OnstatPage) Update() {
	self.title.Lock()
	monitorui.UpdateHeader(true, self.title)
	self.title.Unlock()
}

func (self *OnstatPage) StopUpdates() {
	self.active = false
}

func (self *OnstatPage) GetPageGrid() *ui.Grid {
	self.active = true
	grid := ui.NewGrid()
	termWidth, _ := ui.TerminalDimensions()

	if termWidth < 300 {
		termWidth = 300
	}

	grid.SetRect(0, 0, termWidth, 50)

	grid.Set(
		ui.NewRow(0.6/10, self.title),
		ui.NewRow(0.6/10, self.commandBar),
		ui.NewRow(9.4/10, self.resultsList),
	)

	return grid
}
