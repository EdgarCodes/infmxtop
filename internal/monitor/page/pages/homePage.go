package pages

import (
	"strconv"
	"time"

	ui "github.com/gizak/termui/v3"
	"github.com/gizak/termui/v3/widgets"

	"walmart/infmxtop/internal/informix/structs"
	"walmart/infmxtop/internal/monitor/components/monitorui"
	"walmart/infmxtop/internal/utils"
)

type HomePage struct {
	title          *widgets.Paragraph
	asciiArt       *widgets.Paragraph
	basicInfoLeft  *widgets.List
	basicInfoRight *widgets.List
	commandsLeft   *widgets.List
	commandsRight  *widgets.List
	active         bool
	conn           *utils.WSClient
	commandBar     *widgets.Paragraph
}

func CreateHomePage(conn *utils.WSClient, commandBar *widgets.Paragraph) *HomePage {
	// This should be a component (Navbar)
	engineStatus := structs.GetEngineStatus(conn)

	title := monitorui.GetHeader(true)

	asciiArt := widgets.NewParagraph()
	asciiArt.Text = `
	_____ _   _ ______ __  ____   _________ ____  _____  
	|_   _| \ | |  ____|  \/  \ \ / /__   __/ __ \|  __ \ 
	  | | |  \| | |__  | \  / |\ V /   | | | |  | | |__) |
	  | | | . ' |  __| | |\/| | > <    | | | |  | |  ___/ 
	 _| |_| |\  | |    | |  | |/ . \   | | | |__| | |     
	|_____|_| \_|_|    |_|  |_/_/ \_\  |_|  \____/|_|     
	`
	asciiArt.Border = false

	basicInfoLeft := widgets.NewList()
	basicInfoLeft.Rows = []string{"", "Status:", "Uptime:", "Last Checkpoint:", "LL BKP:", "LL Not BKP:", "LL Total:"}
	basicInfoLeft.Border = false
	basicInfoLeft.TextStyle.Fg = ui.ColorCyan

	basicInfoRight := widgets.NewList()
	basicInfoRight.Rows = []string{"", engineStatus.EngineState, engineStatus.Uptime, engineStatus.LatestCheckpoint,
		strconv.Itoa(engineStatus.LLBackedUp), strconv.Itoa(engineStatus.LLNotBackedUp), strconv.Itoa(engineStatus.LLTotal)}
	basicInfoRight.Border = false

	commandsLeft := widgets.NewList()
	commandsLeft.Rows = []string{"s - Sessions", "b - Bottlenecks", "l - Locks", "u - Upstats", "h - Health Check"}
	commandsLeft.Border = false

	commandsRight := widgets.NewList()
	commandsRight.Rows = []string{"m - Memory", "c - Corruption Check", "B - Backups", "l - Logical logs", "H - Help"}
	commandsRight.Border = false

	homepage := HomePage{
		title:          title,
		asciiArt:       asciiArt,
		basicInfoLeft:  basicInfoLeft,
		basicInfoRight: basicInfoRight,
		commandsLeft:   commandsLeft,
		commandsRight:  commandsRight,
		active:         false,
		conn:           conn,
		commandBar:     commandBar,
	}

	go func() {
		ticker := time.NewTicker(time.Second * 3)
		defer ticker.Stop()
		for range ticker.C {
			if homepage.active {
				homepage.Update()
			} else {
				return
			}
		}
	}()

	return &homepage
}

func (self *HomePage) Update() {
	self.title.Lock()
	self.basicInfoRight.Lock()

	engineStatus := structs.GetEngineStatus(self.conn)

	monitorui.UpdateHeader(true, self.title)

	self.basicInfoRight.Rows = []string{"", engineStatus.EngineState, engineStatus.Uptime, engineStatus.LatestCheckpoint,
		strconv.Itoa(engineStatus.LLBackedUp), strconv.Itoa(engineStatus.LLNotBackedUp), strconv.Itoa(engineStatus.LLTotal)}

	self.title.Unlock()
	self.basicInfoRight.Unlock()
}

func (self *HomePage) StopUpdates() {
	self.active = false
}

func (self *HomePage) GetPageGrid() *ui.Grid {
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
		ui.NewRow(1.8/10,
			ui.NewCol(1.6/8, self.asciiArt),
			ui.NewCol(0.5/8, self.basicInfoLeft),
			ui.NewCol(2.0/8, self.basicInfoRight),
		),
		ui.NewRow(5.0/10,
			ui.NewCol(0.75/8, self.commandsLeft),
			ui.NewCol(0.75/8, self.commandsRight),
		),
	)

	return grid
}
