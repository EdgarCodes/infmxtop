package sessions

import (
	"sort"
	"time"

	"walmart/infmxtop/internal/monitor/components/monitorui"
	"walmart/infmxtop/internal/utils"

	"walmart/infmxtop/internal/informix/structs"

	ui "github.com/gizak/termui/v3"
	"github.com/gizak/termui/v3/widgets"
)

type SessionsPage struct {
	title         *widgets.Paragraph
	sessionsTable *monitorui.Table
	active        bool
	conn          *utils.WSClient
	commandBar    *widgets.Paragraph
	sortBy        string

	watched          bool
	startingSessions []structs.Session // Used only for watching sessions
}

func CreateSessionsPage(conn *utils.WSClient, commandBar *widgets.Paragraph, sortBy string, watched bool) *SessionsPage {
	title := monitorui.GetHeader(true)
	sessions := structs.GetSessions(conn, sortBy, watched)

	sessionsTable := monitorui.NewTable()
	sessionsTable.Rows = [][]string{
		{"SID", "PID", "USER", "APPLICATION", "CPU", "MEMORY", "TOTAL MEM", "STATE", "BREADS", "BWRITES", "DATABASE"},
	}

	var startingSessions []structs.Session
	if watched {
		updateWatchedSessions(&startingSessions, &sessions, sortBy)
	}

	sessionsList := structs.SessionsToTable(sessions)

	utils.DebugLog(sessionsList)

	sessionsTable.Rows = append(sessionsTable.Rows, sessionsList...)

	// TODO move this to own container
	headerStyle := ui.NewStyle(ui.ColorYellow, ui.ColorClear, ui.ModifierBold)
	sessionsTable.Border = false
	sessionsTable.ColumnSeparator = false
	sessionsTable.RowStyles[0] = headerStyle
	sessionsTable.RowSeparator = false
	sessionsTable.ColumnWidths = []int{10, 10, 15, 30, 10, 10, 10, 15, 10, 10, 10}
	sessionsTable.TextStyle = ui.NewStyle(ui.ColorWhite)

	sessionsPage := SessionsPage{
		title:            title,
		sessionsTable:    sessionsTable,
		active:           false,
		conn:             conn,
		commandBar:       commandBar,
		sortBy:           sortBy,
		watched:          watched,
		startingSessions: startingSessions,
	}

	go func() {
		ticker := time.NewTicker(time.Second * 3)
		defer ticker.Stop() // Ensure the ticker is stopped when the goroutine exits
		for range ticker.C {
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
	self.sessionsTable.Lock()
	monitorui.UpdateHeader(true, self.title)
	sessions := structs.GetSessions(self.conn, self.sortBy, self.watched)

	if self.watched {
		updateWatchedSessions(&self.startingSessions, &sessions, self.sortBy)
	}

	sessionsList := structs.SessionsToTable(sessions)

	self.sessionsTable.Rows = [][]string{
		{"SID", "PID", "USER", "APPLICATION", "CPU", "MEMORY", "TOTAL MEM", "STATE", "BREADS", "BWRITES", "DATABASE"},
	}
	self.sessionsTable.Rows = append(self.sessionsTable.Rows, sessionsList...)

	self.title.Unlock()
	self.sessionsTable.Unlock()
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
		ui.NewRow(0.6/10, self.commandBar),
		ui.NewRow(9.4/10, self.sessionsTable),
	)

	return grid
}

func updateWatchedSessions(startingSessions *[]structs.Session, sessions *[]structs.Session, sortBy string) {
	// Build lookup maps
	startMap := make(map[int]structs.Session, len(*startingSessions))
	for _, s := range *startingSessions {
		startMap[s.SessionID] = s
	}

	currMap := make(map[int]structs.Session, len(*sessions))
	for _, s := range *sessions {
		currMap[s.SessionID] = s
	}

	// Update or add sessions
	for i, cur := range *sessions {
		if start, ok := startMap[cur.SessionID]; ok {
			// Existing session, compute CPU delta
			(*sessions)[i].CPU = cur.CPU - start.CPU
			(*sessions)[i].BufferReads = cur.BufferReads - start.BufferReads
			(*sessions)[i].BufferWrites = cur.BufferWrites - start.BufferWrites
		} else {
			// New session, add to baseline and set delta to 0
			*startingSessions = append(*startingSessions, cur)
			(*sessions)[i].CPU = 0
			(*sessions)[i].BufferReads = 0
			(*sessions)[i].BufferWrites = 0
		}
	}

	// Add sessions that were in startingSessions but not in sessions
	for _, s := range *startingSessions {
		if _, ok := currMap[s.SessionID]; !ok {
			*sessions = append(*sessions, s)
		}
	}

	// Sort by provided column
	sort.Slice(*sessions, func(i, j int) bool {
		if sortBy == "cpu" {
			return (*sessions)[i].CPU > (*sessions)[j].CPU
		} else if sortBy == "bufferreads" {
			return (*sessions)[i].BufferReads > (*sessions)[j].BufferReads
		} else if sortBy == "bufferwrites" {
			return (*sessions)[i].BufferWrites > (*sessions)[j].BufferWrites
		} else {
			return (*sessions)[i].CPU > (*sessions)[j].CPU
		}
	})
}
