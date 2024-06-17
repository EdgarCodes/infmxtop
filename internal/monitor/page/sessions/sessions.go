package sessions

import (
	"time"

	ui "github.com/gizak/termui/v3"
	"github.com/gizak/termui/v3/widgets"
)

type SessionsPage struct {
	title  *widgets.Paragraph
	active bool
}

func CreateSessionsPage() *SessionsPage {
	// This should be a component (Navbar)
	title := widgets.NewParagraph()
	currentTime := time.Now().Format("02/01/06 - 15:04:05")
	title.Text = "[Informix TOP] " + currentTime + ", refresh=1secs (Press 'q' to quit)"
	title.BorderTop = false
	title.BorderLeft = false
	title.BorderRight = false

	sessionsPage := SessionsPage{
		title:  title,
		active: false,
	}

	go func() {
		for range time.NewTicker(time.Second).C {
			if sessionsPage.active {
				sessionsPage.Update()
			} else {
				return
			}
		}
	}()

	return &sessionsPage
}

func (self *SessionsPage) Update() {
	self.title.Lock()
	currentTime := time.Now().Format("02/01/06 - 15:04:05")
	self.title.Text = "[Informix TOP] " + currentTime + ", refresh=1secs (Press 'q' to quit)"
	self.title.Unlock()
}

func (self *SessionsPage) StopUpdates() {
	self.active = false
}

func (self *SessionsPage) GetPageGrid() *ui.Grid {
	self.active = true
	grid := ui.NewGrid()
	termWidth, _ := ui.TerminalDimensions()

	if termWidth < 300 {
		termWidth = 300
	}

	grid.SetRect(0, 0, termWidth, 50)

	grid.Set(
		ui.NewRow(0.6/10, self.title),
	)

	return grid
}
