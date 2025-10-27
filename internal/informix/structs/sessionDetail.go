package structs

import (
	"encoding/json"
	"fmt"
	"log"
	"strconv"
	"walmart/infmxtop/internal/utils"
)

type SessionLocks struct {
	Database string `json:"database"`
	TabName  string `json:"tabName"`
	RowID    int    `json:"rowidlk"`
	KeyNum   int    `json:"keynum"`
	LockType string `json:"type"`
}

func GetSessionLocksList(sessionLocks []SessionLocks) [][]string {
	var sessionLocksList [][]string
	for _, i := range sessionLocks {
		sessionLocksList = append(
			sessionLocksList, []string{
				i.Database, i.TabName, strconv.Itoa(i.RowID), strconv.Itoa(i.KeyNum), i.LockType,
			})
	}

	return sessionLocksList
}

type SessionDetails struct {
	LockReqs   int            `json:"lockReqs"`
	LocksHeld  int            `json:"locksHeld"`
	LockWaits  int            `json:"lockWaits"`
	IsReads    int            `json:"isReads"`
	IsWrites   int            `json:"isWrites"`
	PageReads  int            `json:"pageReads"`
	PageWrites int            `json:"pageWrites"`
	SeqScans   int            `json:"seqscans"`
	Locks      []SessionLocks `json:"locks"`
}

type FullInformixSession struct {
	Session        Session        `json:"session"`
	SessionDetails SessionDetails `json:"sessionDetails"`
}

func GetSessionDetails(conn *utils.WSClient, sessionID string) *FullInformixSession {
	message := fmt.Sprintf(`{"action": "session-details", "details": {"sessionID": "%s"}}`, sessionID)
	response, err := conn.Request(message)
	if err != nil {
		log.Fatal("Error writing message to WebSocket:", err)
	}

	var fullInformixSession FullInformixSession
	err = json.Unmarshal(response, &fullInformixSession)

	if err != nil {
		fmt.Println("Error decoding JSON:", err)
		return nil
	}

	return &fullInformixSession
}
