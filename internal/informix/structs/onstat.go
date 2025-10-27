package structs

import (
	"encoding/json"
	"fmt"
	"log"
	"walmart/infmxtop/internal/utils"
)

type OnstatResult struct {
	CMDResult string `json:"cmdResult"`
}

func GetOnstatCMD(conn *utils.WSClient, command string, sessionID string) *OnstatResult {
	message := fmt.Sprintf(`{"action": "onstat", "details": {"onstatCMD":"%s", "sessionID": %s}}`, command, sessionID)
	response, err := conn.Request(message)
	if err != nil {
		log.Fatal("Error writing message to WebSocket:", err)
	}
	var onstatRes OnstatResult
	err = json.Unmarshal(response, &onstatRes)

	if err != nil {
		fmt.Println("Error decoding JSON:", err)
		return nil
	}
	return &onstatRes
}
