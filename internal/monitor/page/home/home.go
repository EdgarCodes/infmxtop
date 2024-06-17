package home

import (
	"time"

	"walmart/infmxtop/internal/informix"

	ui "github.com/gizak/termui/v3"
	"github.com/gizak/termui/v3/widgets"
)

type HomePage struct {
	title          *widgets.Paragraph
	asciiArt       *widgets.Paragraph
	basicInfoLeft  *widgets.List
	basicInfoRight *widgets.List
	commandsLeft   *widgets.List
	commandsRight  *widgets.List
	active         bool
}

func CreateHomePage() *HomePage {
	// This should be a component (Navbar)
	title := widgets.NewParagraph()
	currentTime := time.Now().Format("02/01/06 - 15:04:05")
	title.Text = "[Informix TOP] " + currentTime + ", refresh=3secs (Press 'q' to quit)"
	title.BorderTop = false
	title.BorderLeft = false
	title.BorderRight = false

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
	basicInfoLeft.Rows = []string{"", "Status:", "Uptime:", "Last Checkpoint:"}
	basicInfoLeft.Border = false
	basicInfoLeft.PaddingTop = 3
	basicInfoLeft.TextStyle.Fg = ui.ColorCyan

	basicInfoRight := widgets.NewList()
	engineStatus := informix.InformixStatus()
	basicInfoRight.Rows = []string{"", engineStatus.EngineState, engineStatus.Uptime, "2024/06/03- 21:55:21"}
	basicInfoRight.Border = false
	basicInfoRight.PaddingTop = 3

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
	}

	go func() {
		for range time.NewTicker(time.Second * 3).C {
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
	currentTime := time.Now().Format("02/01/06 - 15:04:05")
	self.title.Text = "[Informix TOP] " + currentTime + ", refresh=1secs (Press 'q' to quit)"

	engineStatus := informix.InformixStatus()
	self.basicInfoRight.Rows = []string{"", engineStatus.EngineState, engineStatus.Uptime, "2024/06/03- 21:55:21"}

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
