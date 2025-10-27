package sessiondetail

import (
	"fmt"
	"strconv"
	"time"
	"walmart/infmxtop/internal/informix/structs"
	"walmart/infmxtop/internal/monitor/components/monitorui"
	"walmart/infmxtop/internal/utils"

	ui "github.com/gizak/termui/v3"
	"github.com/gizak/termui/v3/widgets"
)

type SessionDetailsPage struct {
	title             *widgets.Paragraph
	commandBar        *widgets.Paragraph
	userContainer     *monitorui.Table
	lockInfoContainer *monitorui.Table
	locksTable        *monitorui.Table
	waitsTable        *monitorui.Table
	ioContainer       *monitorui.Table
	perfContainer     *monitorui.Table
	sqlContainer      *widgets.Paragraph
	conn              *utils.WSClient
	active            bool

	sessionID           string
	intialCPUTime       float64
	initialLockWaits    int
	initialLocksReq     int
	initialBufferReads  int
	initialBufferWrites int
}

func CreateSessionDetailsPage(conn *utils.WSClient, commandBar *widgets.Paragraph, sessionID string) *SessionDetailsPage {
	// Required Header
	title := monitorui.GetHeader(true)

	// Get details session data
	fullSession := structs.GetSessionDetails(conn, sessionID)
	session := fullSession.Session
	sessionDetails := fullSession.SessionDetails

	// User Container
	userContainer := monitorui.NewTable()
	userContainer.Title = "User"
	userContainer.ColumnSeparator = false
	userContainer.RowSeparator = false
	userContainer.HeaderSeparator = false
	userContainer.BorderStyle = ui.NewStyle(ui.Color(244))
	userContainer.Rows = [][]string{
		{"Session ID:", strconv.Itoa(session.SessionID)},
		{"Thread ID:", strconv.Itoa(session.ThreadID)},
		{"User:", session.User},
		{"Application:", session.Application},
		{"Hostname:", session.Hostname},
		{"Database:", session.Database},
		{"State:", session.ConnectionState},
	}
	userContainer.ColumnWidths = []int{20, 40}

	// Lock Info Container
	lockInfoContainer := monitorui.NewTable()
	lockInfoContainer.Title = "Lock Info"
	lockInfoContainer.ColumnSeparator = false
	lockInfoContainer.RowSeparator = false
	lockInfoContainer.HeaderSeparator = false
	lockInfoContainer.BorderStyle = ui.NewStyle(ui.Color(244))
	lockInfoContainer.Rows = [][]string{
		{"Lock Requests:", strconv.Itoa(sessionDetails.LockReqs)},
		{"Recent Reqs:", "0"},
		{"Held Locks:", strconv.Itoa(sessionDetails.LocksHeld)},
		{"Lock Waits:", strconv.Itoa(sessionDetails.LockWaits)},
		{"Recent Waits:", "0"},
		{"Isolation:", session.Isolation},
		{"Lock Mode:", session.LockMode},
	}
	lockInfoContainer.ColumnWidths = []int{20, 40}

	// IO Info Container
	ioContainer := monitorui.NewTable()
	ioContainer.Title = "IO Info"
	ioContainer.ColumnSeparator = false
	ioContainer.RowSeparator = false
	ioContainer.HeaderSeparator = false
	ioContainer.BorderStyle = ui.NewStyle(ui.Color(244))
	ioContainer.Rows = [][]string{
		{"Reads:", strconv.Itoa(sessionDetails.IsReads)},
		{"Writes:", strconv.Itoa(sessionDetails.IsWrites)},
		{"Page Reads:", strconv.Itoa(sessionDetails.PageReads)},
		{"Page Writes:", strconv.Itoa(sessionDetails.PageWrites)},
		{"Buffer Reads:", strconv.Itoa(session.BufferReads)},
		{"Recent BReads:", "0"},
		{"Buffer Writes:", strconv.Itoa(session.BufferWrites)},
		{"Recent BWrites:", "0"},
	}
	ioContainer.ColumnWidths = []int{20, 40}

	// Performance Metrics Container
	perfContainer := monitorui.NewTable()
	perfContainer.Title = "Perfomance Info"
	perfContainer.ColumnSeparator = false
	perfContainer.RowSeparator = false
	perfContainer.HeaderSeparator = false
	perfContainer.BorderStyle = ui.NewStyle(ui.Color(244))
	perfContainer.Rows = [][]string{
		{"Connected Time:", session.ConnectedTime},
		{"Last Execution:", session.LastRunTime},
		{"CPU Time:", fmt.Sprintf("%.2f", session.CPU)},
		{"Recent CPU Time:", "0"},
		{"Memory:", strconv.Itoa(session.Memory)},
		{"Free Memory:", strconv.Itoa(session.TotalMemory - session.Memory)},
		{"Total Memory:", strconv.Itoa(session.TotalMemory)},
		{"Seq Scans:", strconv.Itoa(sessionDetails.SeqScans)},
	}
	perfContainer.ColumnWidths = []int{20, 40}

	// Lock Table
	locksTable := monitorui.NewTable()
	locksTable.Title = "Session Locks"
	locksTable.ColumnSeparator = false
	locksTable.RowSeparator = false
	locksTable.HeaderSeparator = false
	locksTable.BorderStyle = ui.NewStyle(ui.Color(244))
	locksTable.Rows = [][]string{
		{"Database", "Table", "RowID", "KeyNum", "Type"},
	}
	headerStyle := ui.NewStyle(ui.ColorYellow, ui.ColorClear, ui.ModifierBold)
	locksTable.RowStyles[0] = headerStyle
	locksList := structs.GetSessionLocksList(sessionDetails.Locks)
	locksTable.Rows = append(locksTable.Rows, locksList...)
	locksTable.ColumnWidths = []int{15, 15, 10, 10, 30}

	// Waits Table
	waitsTable := monitorui.NewTable()
	waitsTable.Title = "Current Session Waits"
	waitsTable.ColumnSeparator = false
	waitsTable.RowSeparator = false
	waitsTable.HeaderSeparator = false
	sessionWaits := structs.GetSessionWaitList(session.SessionWaits)
	waitsTable.Rows = [][]string{
		{"Latch Wait", "Lock Wait", "Buffer Wait", "CKPT Wait", "Critical TX"},
		sessionWaits,
	}
	waitsTable.RowStyles[0] = headerStyle
	// waitsTable.ColumnWidths = []int{15, 15, 10, 10, 30}

	sqlContainer := widgets.NewParagraph()
	sqlContainer.Title = "Last Executed SQL (onstat -g ses <SID> for full SQL)"
	sqlContainer.Text = fmt.Sprintf("\n %s", session.SQL)

	sessionDetailsPage := SessionDetailsPage{
		title:               title,
		userContainer:       userContainer,
		locksTable:          locksTable,
		waitsTable:          waitsTable,
		lockInfoContainer:   lockInfoContainer,
		ioContainer:         ioContainer,
		perfContainer:       perfContainer,
		sqlContainer:        sqlContainer,
		active:              false,
		conn:                conn,
		commandBar:          commandBar,
		sessionID:           sessionID,
		intialCPUTime:       session.CPU,
		initialLockWaits:    sessionDetails.LockWaits,
		initialLocksReq:     sessionDetails.LockReqs,
		initialBufferReads:  session.BufferReads,
		initialBufferWrites: session.BufferWrites,
	}

	go func() {
		ticker := time.NewTicker(time.Second * 3)
		defer ticker.Stop() // Ensure the ticker is stopped when the goroutine exits
		for range ticker.C {
			if sessionDetailsPage.active {
				sessionDetailsPage.Update()
			} else {
				return
			}
		}
	}()

	return &sessionDetailsPage
}

func (self *SessionDetailsPage) Update() {
	self.title.Lock()
	self.locksTable.Lock()
	self.lockInfoContainer.Lock()
	self.ioContainer.Lock()
	self.perfContainer.Lock()
	self.waitsTable.Lock()
	self.sqlContainer.Lock()

	monitorui.UpdateHeader(true, self.title)

	fullSession := structs.GetSessionDetails(self.conn, self.sessionID)

	self.lockInfoContainer.Rows = [][]string{
		{"Lock Requests:", strconv.Itoa(fullSession.SessionDetails.LockReqs)},
		{"Recent Reqs:", strconv.Itoa(fullSession.SessionDetails.LockReqs - self.initialLocksReq)},
		{"Held Locks:", strconv.Itoa(fullSession.SessionDetails.LocksHeld)},
		{"Lock Waits:", strconv.Itoa(fullSession.SessionDetails.LockWaits)},
		{"Recent Waits:", strconv.Itoa(fullSession.SessionDetails.LockWaits - self.initialLockWaits)},
		{"Isolation:", fullSession.Session.Isolation},
		{"Lock Mode:", fullSession.Session.LockMode},
	}

	self.ioContainer.Rows = [][]string{
		{"Reads:", strconv.Itoa(fullSession.SessionDetails.IsReads)},
		{"Writes:", strconv.Itoa(fullSession.SessionDetails.IsWrites)},
		{"Page Reads:", strconv.Itoa(fullSession.SessionDetails.PageReads)},
		{"Page Writes:", strconv.Itoa(fullSession.SessionDetails.PageWrites)},
		{"Buffer Reads:", strconv.Itoa(fullSession.Session.BufferReads)},
		{"Recent BReads:", strconv.Itoa(fullSession.Session.BufferReads - self.initialBufferReads)},
		{"Buffer Writes:", strconv.Itoa(fullSession.Session.BufferWrites)},
		{"Recent BWrites:", strconv.Itoa(fullSession.Session.BufferWrites - self.initialBufferWrites)},
	}

	self.perfContainer.Rows = [][]string{
		{"Connected Time:", fullSession.Session.ConnectedTime},
		{"Last Execution:", fullSession.Session.LastRunTime},
		{"CPU Time:", strconv.Itoa(int(fullSession.Session.CPU))},
		{"Recent CPU Time:", fmt.Sprintf("%.2f", fullSession.Session.CPU-self.intialCPUTime)},
		{"Memory:", strconv.Itoa(fullSession.Session.Memory)},
		{"Free Memory:", strconv.Itoa(fullSession.Session.TotalMemory - fullSession.Session.Memory)},
		{"Total Memory:", strconv.Itoa(fullSession.Session.TotalMemory)},
		{"Seq Scans:", strconv.Itoa(fullSession.SessionDetails.SeqScans)},
	}

	self.sqlContainer.Text = fmt.Sprintf("\n %s", fullSession.Session.SQL)

	self.locksTable.Rows = [][]string{
		{"Database", "Table", "RowID", "KeyNum", "Type"},
	}
	locksList := structs.GetSessionLocksList(fullSession.SessionDetails.Locks)
	self.locksTable.Rows = append(self.locksTable.Rows, locksList...)

	sessionWaits := structs.GetSessionWaitList(fullSession.Session.SessionWaits)
	self.waitsTable.Rows = [][]string{
		{"Latch Wait", "Lock Wait", "Buffer Wait", "CKPT Wait", "Critical TX"},
		sessionWaits,
	}

	self.title.Unlock()
	self.locksTable.Unlock()
	self.lockInfoContainer.Unlock()
	self.ioContainer.Unlock()
	self.perfContainer.Unlock()
	self.waitsTable.Unlock()
	self.sqlContainer.Unlock()
}

func (self *SessionDetailsPage) StopUpdates() {
	self.active = false
}

func (self *SessionDetailsPage) GetPageGrid() *ui.Grid {
	self.active = true
	grid := ui.NewGrid()
	termWidth, _ := ui.TerminalDimensions()

	if termWidth < 300 {
		termWidth = 300
	}

	grid.SetRect(0, 0, termWidth, 50)

	grid.Set(
		ui.NewRow(0.65/11, self.title),
		ui.NewRow(0.65/11, self.commandBar),
		ui.NewRow(3.9/11,
			ui.NewCol(2.0/8,
				ui.NewRow(1.0/2.0, self.userContainer),
				ui.NewRow(1.0/2.0, self.lockInfoContainer),
			),
			ui.NewCol(2.0/8, ui.NewRow(1, self.locksTable)),
		),
		ui.NewRow(2.3/11,
			ui.NewCol(2.0/8, self.ioContainer),
			ui.NewCol(2.0/8, self.perfContainer),
		),
		ui.NewRow(1.5/11, ui.NewCol(4.0/8, self.sqlContainer)),
		ui.NewRow(1.0/11, ui.NewCol(4.0/8, self.waitsTable)),
	)
	return grid
}
