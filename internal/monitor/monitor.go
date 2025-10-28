package monitor

import (
	"fmt"
	"strings"
	"sync"
	"time"
	"walmart/infmxtop/internal/monitor/components/monitorui"
	"walmart/infmxtop/internal/monitor/page"
	"walmart/infmxtop/internal/monitor/page/pages"
	"walmart/infmxtop/internal/remote"
	"walmart/infmxtop/internal/utils"

	ui "github.com/gizak/termui/v3"
	"github.com/gizak/termui/v3/widgets"
)

type State string

const (
	StateConnecting State = "connecting"
	StateCommand    State = "command"
	StateIdle       State = "idle"
	StateExecuting  State = "executing"
	StateLogin      State = "login"
)

func Display() error {
	// Displays TUI to user
	if err := ui.Init(); err != nil {
		return err
	}
	defer ui.Close()

	drawTicker := time.NewTicker(time.Second * 3).C
	uiEvents := ui.PollEvents()

	// Initialize Monitor Variables
	state := StateLogin // State determines when user can interact and how
	cursorPos := 0      // If in a typing state, it will keep track of character user is at
	loginValuePos := 1  // Used for login values (username, pass, and server)
	inputBuffer := ""   // Current input user is typing
	connected := false  // Value to determine if user is connected to API

	running := true
	var conn utils.WSClient        // Websocket connection for API
	var connectionValues [3]string // Values for connecting to API

	// Create command bar
	commandBar := monitorui.GetCommandBar()

	// Create login list
	loginValues := widgets.NewList()
	loginValues.Rows = []string{"", "", "", "", "", ""}
	loginValues.Border = false

	// Start with login page
	var currentPage page.Page = pages.CreateLoginPage(commandBar, loginValues)
	var currentPageGrid = currentPage.GetPageGrid()

	ui.Render(currentPageGrid)

	// Setup login list interactable
	utils.UpdateLoginList(loginValues, loginValuePos, inputBuffer, cursorPos)

	for running {
		select {
		case <-drawTicker:
			ui.Render(currentPageGrid)
		case e := <-uiEvents:
			switch e.ID {
			case ":":
				// Ensure user can run commands
				if state != StateCommand && state != StateConnecting && state != StateExecuting {
					if state == StateLogin {
						loginValues.Rows[loginValuePos] = ""
						ui.Render(loginValues)
					}

					state = StateCommand
					inputBuffer = ":" // Start the command with ':'
					cursorPos = 1
					utils.UpdateCommandBar(commandBar, inputBuffer, cursorPos)
				}
			case "<Left>": // Move cursor left
				if state == StateCommand || state == StateLogin {
					if (state == StateCommand && cursorPos > 1) || (state == StateLogin && cursorPos > 0) {
						cursorPos--
					}

					if state == StateCommand {
						utils.UpdateCommandBar(commandBar, inputBuffer, cursorPos)
					} else {
						utils.UpdateLoginList(loginValues, loginValuePos, inputBuffer, cursorPos)
					}

				}
			case "<Right>": // Move cursor right
				if (state == StateCommand && cursorPos > 0) || (state == StateLogin && cursorPos >= 0) {
					if cursorPos < len(inputBuffer) {
						cursorPos++
					}

					if state == StateCommand {
						utils.UpdateCommandBar(commandBar, inputBuffer, cursorPos)
					} else {
						utils.UpdateLoginList(loginValues, loginValuePos, inputBuffer, cursorPos)
					}
				}
			case "<Backspace>", "<Ctrl-H>", "<C-<Backspace>>":
				if (state == StateCommand && len(inputBuffer) > 1 && cursorPos > 1) || (state == StateLogin && len(inputBuffer) > 0 && cursorPos > 0) {
					inputBuffer = utils.DeleteAt(inputBuffer, cursorPos-1)
					cursorPos--

					if state == StateCommand {
						utils.UpdateCommandBar(commandBar, inputBuffer, cursorPos)
					} else {
						utils.UpdateLoginList(loginValues, loginValuePos, inputBuffer, cursorPos)
					}
				}
			case "<Enter>":
				if state == StateCommand {
					// Process the command input
					command := strings.TrimSpace(inputBuffer[1:]) // Extract command without the ':'
					commandBar.Text = fmt.Sprintf("Executing command: %s", command)
					state = StateExecuting
					inputBuffer = ""
					cursorPos = 0
					MapCommand(command, &running, &currentPage, &currentPageGrid, &conn, connected, commandBar, false)

					if !connected {
						state = StateLogin
						utils.UpdateLoginList(loginValues, loginValuePos, inputBuffer, cursorPos)
					} else {
						state = StateIdle // Reset the state once completed
					}

				} else if state == StateLogin {
					if loginValuePos < 3 {
						// Looping through each value in the login info list
						connectionValues[loginValuePos-1] = inputBuffer
						display := inputBuffer
						if loginValuePos == 2 {
							// Do not display password (second input)
							display = strings.Repeat("*", len(inputBuffer))
						}
						loginValues.Rows[loginValuePos] = display

						cursorPos = 0
						inputBuffer = ""
						loginValuePos++
						utils.UpdateLoginList(loginValues, loginValuePos, inputBuffer, cursorPos)
					} else {
						// Set final values
						connectionValues[loginValuePos-1] = inputBuffer
						loginValues.Rows[loginValuePos] = inputBuffer

						// Set state to connecting to prevent user interaction
						state = StateConnecting

						// Set message
						loginValues.Rows[5] = "Connecting to server, please wait..."
						ui.Render(loginValues)

						raw_connection, err := remote.WebsocketConnect(connectionValues[2])

						if err != nil {
							state = StateLogin
							cursorPos = 0
							loginValuePos = 1
							inputBuffer = ""
							// Reset login values
							for _, i := range []int{1, 2, 3} {
								connectionValues[i-1] = ""
								loginValues.Rows[i] = ""
							}
							loginValues.Rows[5] = err.Error()
							utils.UpdateLoginList(loginValues, loginValuePos, inputBuffer, cursorPos)
						} else {
							conn = utils.WSClient{
								Conn:    raw_connection,
								ReqMu:   sync.Mutex{},
								WriteMu: sync.Mutex{},
							}
							defer conn.Conn.Close()

							// Reset values
							state = StateIdle
							connected = true
							cursorPos = 0
							inputBuffer = ""

							// Set header to include server name
							monitorui.CURRENTSERVER = connectionValues[2]

							// Move to main page
							MapCommand("help", &running, &currentPage, &currentPageGrid, &conn, connected, commandBar, true)
						}
					}
				}
			case "<Escape>":
				if state == StateCommand {
					commandBar.Text = ""
					inputBuffer = ""
					cursorPos = 0

					if !connected {
						state = StateLogin
						utils.UpdateLoginList(loginValues, loginValuePos, inputBuffer, cursorPos)
					} else {
						state = StateIdle
					}

					ui.Render(commandBar)
				}
			default:
				if state == StateCommand || state == StateLogin {
					if e.ID == "<Space>" { // Handle space explicitly
						inputBuffer = utils.InsertAt(inputBuffer, cursorPos, " ")
						cursorPos++
					} else if len(e.ID) == 1 { // Handle other regular characters
						inputBuffer = utils.InsertAt(inputBuffer, cursorPos, e.ID)
						cursorPos++
					}

					if state == StateCommand {
						utils.UpdateCommandBar(commandBar, inputBuffer, cursorPos)
					} else {
						utils.UpdateLoginList(loginValues, loginValuePos, inputBuffer, cursorPos)
					}
				}
			}
		}
	}

	return nil
}
