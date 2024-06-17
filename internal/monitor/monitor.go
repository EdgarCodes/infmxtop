package monitor

import (
	"time"
	"walmart/infmxtop/internal/monitor/page"
	"walmart/infmxtop/internal/monitor/page/home"
	"walmart/infmxtop/internal/monitor/page/sessions"

	ui "github.com/gizak/termui/v3"
)

func Display() error {
	// Displays TUI to user
	if err := ui.Init(); err != nil {
		return err
	}
	defer ui.Close()

	drawTicker := time.NewTicker(time.Second * 3).C
	uiEvents := ui.PollEvents()

	// Start with home page
	var currentPage page.Page = home.CreateHomePage()
	var currentPageGrid = currentPage.GetPageGrid()
	ui.Render(currentPageGrid)

	for {
		select {
		case <-drawTicker:
			ui.Render(currentPageGrid)
		case e := <-uiEvents:
			switch e.ID {
			case "q":
				return nil
			case "s":
				sessionsPage := sessions.CreateSessionsPage()

				// stop previous updates
				currentPage.StopUpdates()

				currentPage = sessionsPage
				currentPageGrid = sessionsPage.GetPageGrid()
				ui.Render(currentPageGrid)
			}
		}
	}
}
