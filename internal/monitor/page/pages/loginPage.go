package pages

import (
	"time"

	ui "github.com/gizak/termui/v3"
	"github.com/gizak/termui/v3/widgets"

	"walmart/infmxtop/internal/monitor/components/monitorui"
)

type LoginPage struct {
	title        *widgets.Paragraph
	asciiArt     *widgets.Paragraph
	loginColumns *widgets.List
	loginValues  *widgets.List
	commandBar   *widgets.Paragraph
	active       bool
}

func CreateLoginPage(commandBar *widgets.Paragraph, loginValues *widgets.List) *LoginPage {
	title := monitorui.GetHeader(false)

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

	loginColumns := widgets.NewList()
	loginColumns.Rows = []string{"", "Username:", "Password:", "Server:"}
	loginColumns.Border = false
	loginColumns.TextStyle.Fg = ui.ColorCyan

	loginPage := LoginPage{
		title:        title,
		asciiArt:     asciiArt,
		loginColumns: loginColumns,
		loginValues:  loginValues,
		commandBar:   commandBar,
		active:       false,
	}

	go func() {
		ticker := time.NewTicker(time.Second * 3)
		defer ticker.Stop()
		for range ticker.C {
			if loginPage.active {
				loginPage.Update()
			} else {
				return
			}
		}
	}()

	return &loginPage
}

func (self *LoginPage) Update() {
	self.title.Lock()
	monitorui.UpdateHeader(false, self.title)
	self.title.Unlock()
}

func (self *LoginPage) StopUpdates() {
	self.active = false
}

func (self *LoginPage) GetPageGrid() *ui.Grid {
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
		),
		ui.NewRow(2.5/10,
			ui.NewCol(0.3/8, self.loginColumns),
			ui.NewCol(7.7/8, self.loginValues),
		),
	)

	return grid
}
