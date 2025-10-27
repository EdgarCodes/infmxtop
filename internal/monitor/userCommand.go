package monitor

import (
	"strings"
	"walmart/infmxtop/internal/monitor/page"
	"walmart/infmxtop/internal/monitor/page/home"
	onstatpage "walmart/infmxtop/internal/monitor/page/onstatPage"
	sessiondetail "walmart/infmxtop/internal/monitor/page/sessionDetail"
	"walmart/infmxtop/internal/monitor/page/sessions"
	"walmart/infmxtop/internal/utils"

	ui "github.com/gizak/termui/v3"
	"github.com/gizak/termui/v3/widgets"
)

var VALID_COMMANDS = []string{"quit", "sessions", "help", "session", "onstat"}
var VALID_UNCONNECTED_COMMANDS = []string{"quit"}

func MapCommand(command string, running *bool, currentPage *page.Page, currentPageGrid **ui.Grid, conn *utils.WSClient,
	connected bool, commandBar *widgets.Paragraph, override bool) {
	// Required first command only
	commands := strings.Split(command, " ")

	// full list of accessible items before connection
	if !utils.Contains(VALID_UNCONNECTED_COMMANDS, commands[0]) && !override && !connected {
		commandBar.Text = "Unable to run command while not connected to server."
		ui.Render(commandBar)
		return
	}

	// Full list of items available
	if !utils.Contains(VALID_COMMANDS, commands[0]) && !override {
		commandBar.Text = "Unable to run command. Command is invalid"
		ui.Render(commandBar)
		return
	}

	switch commands[0] {
	case "quit":
		// Send exit message to gracefully stop connection
		if connected {
			message := `{"action": "quit", "details": {}`
			_, err := conn.Request(message)
			if err != nil {
				utils.DebugLog("Error writing exit message to WebSocket:", err)
			}
		}
		*running = false
	case "sessions":
		sortBy := "cpu"
		watched := false

		if len(commands) > 1 {
			sortOptions := []string{"cpu", "memory", "bufferreads", "bufferwrites"}

			if commands[1] == "watch" {
				watched = true
				if len(commands) == 2 {
					// Run command watched
					sortBy = commands[2]
				}
			} else {
				sortBy = commands[1]
			}

			if !utils.Contains(sortOptions, sortBy) {
				// set back to default CPU
				sortBy = "cpu"
			}
		}

		sessionsPage := sessions.CreateSessionsPage(conn, commandBar, sortBy, watched)

		// stop previous updates
		(*currentPage).StopUpdates()

		*currentPage = sessionsPage
		*currentPageGrid = sessionsPage.GetPageGrid()
		ui.Render(*currentPageGrid)
	case "help":
		homePage := home.CreateHomePage(conn, commandBar)

		// stop previous updates
		(*currentPage).StopUpdates()

		*currentPage = homePage
		*currentPageGrid = homePage.GetPageGrid()
		ui.Render(*currentPageGrid)

	case "session":
		// TODO validate that user provided additional value (session id)
		sessionDetailPage := sessiondetail.CreateSessionDetailsPage(conn, commandBar, commands[1])

		// stop previous updates
		(*currentPage).StopUpdates()

		*currentPage = sessionDetailPage
		*currentPageGrid = sessionDetailPage.GetPageGrid()
		ui.Render(*currentPageGrid)

	case "onstat":
		// TODO validate that user provided additional value (session id)
		// stop previous updates
		(*currentPage).StopUpdates()
		onstatPage := onstatpage.CreateOnstatPage(conn, commandBar, "-g ses", commands[3])

		*currentPage = onstatPage
		*currentPageGrid = onstatPage.GetPageGrid()
		ui.Render(*currentPageGrid)
	}
}
