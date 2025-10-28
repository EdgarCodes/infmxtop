package structs

import (
	"encoding/json"
	"log"
	"walmart/infmxtop/internal/utils"
)

type EngineStatus struct {
	EngineState      string `json:"mode"`
	Uptime           string `json:"uptime"`
	ClockTime        string `json:"clockTime"`
	BootTime         string `json:"bootTime"`
	LatestCheckpoint string `json:"latestCheckpoint"`
	LLBackedUp       int    `json:"llBackedUp"`
	LLNotBackedUp    int    `json:"llNotBackedUp"`
	LLTotal          int    `json:"llTotal"`
}

func GetEngineStatus(conn *utils.WSClient) EngineStatus {
	message := `{"action": "engine-status", "details": {}}`
	response, err := conn.Request(message)

	if err != nil {
		log.Fatal("Error writing message to WebSocket:", err)
	}

	// Read a response from the WebSocket
	var engineStatus EngineStatus

	err = json.Unmarshal(response, &engineStatus)

	if err != nil {
		utils.DebugLog("Error decoding JSON:", err)
		engineStatus = EngineStatus{"Unknown", "N/A", "N/A", "N/A", "N/A", 0, 0, 0}
		return engineStatus
	}
	return engineStatus
}
