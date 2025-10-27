package utils

import (
	"fmt"
	"os"
	"time"
)

func Contains(list []string, item string) bool {
	for _, v := range list { // Iterate over each element in the list
		if v == item {
			return true // Return true as soon as the item is found
		}
	}
	return false // Return false if the item was not found
}

func DebugLog(v ...interface{}) {
	file, err := os.OpenFile("debug.log", os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0666)
	if err != nil {
		return
	}
	defer file.Close()

	timestamp := time.Now().Format("2006-01-02 15:04:05")
	msg := fmt.Sprintln(v...)

	// Example line: [2025-10-17 14:23:05] message text
	_, _ = file.WriteString(fmt.Sprintf("[%s] %s", timestamp, msg))
}
