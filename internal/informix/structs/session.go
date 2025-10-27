package structs

import (
	"encoding/json"
	"fmt"
	"log"
	"strconv"
	"walmart/infmxtop/internal/utils"
)

type Session struct {
	SessionID       int         `json:"sessionID"`
	PID             int         `json:"pid"`
	User            string      `json:"user"`
	Application     string      `json:"application"`
	ConnectionState string      `json:"connectionState"`
	Operation       string      `json:"operation"`
	CPU             float64     `json:"cpu"`
	Memory          int         `json:"memory"`
	TotalMemory     int         `json:"totalMemory"`
	BufferReads     int         `json:"bufferReads"`
	BufferWrites    int         `json:"bufferWrites"`
	Database        string      `json:"database"`
	Hostname        string      `json:"hostname"`
	SQL             string      `json:"sql"`
	Isolation       string      `json:"isolation"`
	LockMode        string      `json:"lockMode"`
	ConnectedTime   string      `json:"connectedTime"`
	LastRunTime     string      `json:"lastRun"`
	ThreadID        int         `json:"threadID"`
	SessionWaits    SessionWait `json:"sessionWaits"`
}

func GetSessions(conn *utils.WSClient, orderBy string, watched bool) []Session {
	var message string

	if watched {
		message = fmt.Sprintf(`{"action": "recent-sessions", "details": {"orderBy": "%s"}}`, orderBy)
	} else {
		message = fmt.Sprintf(`{"action": "sessions", "details": {"orderBy": "%s"}}`, orderBy)
	}

	response, err := conn.Request(message)
	if err != nil {
		log.Fatal("Error writing message to WebSocket:", err)
	}

	var sessions []Session
	err = json.Unmarshal(response, &sessions)

	if err != nil {
		fmt.Println("Error decoding JSON:", err)
		return []Session{}
	}

	return sessions
}

func SessionsToTable(sessions []Session) [][]string {
	var sessionsList [][]string

	for _, i := range sessions {
		sessionsList = append(
			sessionsList, []string{
				strconv.Itoa(i.SessionID), strconv.Itoa(i.PID), i.User, i.Application, fmt.Sprintf("%.2f", i.CPU), strconv.Itoa(i.Memory),
				strconv.Itoa(i.TotalMemory), i.ConnectionState, strconv.Itoa(i.BufferReads), strconv.Itoa(i.BufferWrites), i.Database,
			})
	}

	return sessionsList
}

type SessionWait struct {
	LatchWait  bool `json:"latchWait"`
	LockWait   bool `json:"lockWait"`
	BufferWait bool `json:"bufferWait"`
	CkptWait   bool `json:"ckptWait"`
	CriticalTx bool `json:"criticalTx"`
}

func GetSessionWaitList(sessionWaits SessionWait) []string {
	return []string{
		strconv.FormatBool(sessionWaits.LatchWait),
		strconv.FormatBool(sessionWaits.LockWait),
		strconv.FormatBool(sessionWaits.BufferWait),
		strconv.FormatBool(sessionWaits.CkptWait),
		strconv.FormatBool(sessionWaits.CriticalTx),
	}
}
