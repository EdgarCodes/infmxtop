package informix

import (
	"fmt"
	"strconv"
	"strings"
	"time"
	"walmart/infmxtop/internal/utils/command"
)

type EngineStatus struct {
	EngineState string
	Uptime      string
}

func InformixStatus() EngineStatus {
	// Check informix online status
	var res = command.RunCommand("set -e; . /u/data/environment; echo 'SELECT sh.sh_mode, sh.sh_boottime, ck.clock_time FROM sysmaster:sysshmvals sh, ( SELECT FIRST 1 clock_time FROM sysmaster:syscheckpoint ck ORDER BY ck.intvl DESC ) ck;' | dbaccess sysmaster 2>/dev/null | awk 'NR==5{print $1, $2, $3}'")

	if res.Err != nil {
		// informix is offline
		engineStatus := EngineStatus{
			EngineState: "Offline",
			Uptime:      "00:00:00",
		}

		return engineStatus
	}

	if res.Retcode == 0 {
		// Requested data was provided
		data := strings.Split(res.Stdout, " ")

		engineState := "Offline"

		switch data[0] {
		case "5":
			engineState = "Online"
		}

		// string to int
		bootTimeStamp := data[1]
		convertedTimeStamp, err := strconv.Atoi(bootTimeStamp)
		if err != nil {
			engineStatus := EngineStatus{
				EngineState: engineState,
				Uptime:      "Unknown",
			}

			return engineStatus
		}

		bootTime := time.Unix(int64(convertedTimeStamp), 0).UTC()
		currentTime := time.Now().UTC()
		uptime := currentTime.Sub(bootTime)

		hours := int(uptime.Hours())
		minutes := int(uptime.Minutes()) % 60
		seconds := int(uptime.Seconds()) % 60

		formattedUptime := fmt.Sprintf("%02d:%02d:%02d", hours, minutes, seconds)

		engineStatus := EngineStatus{
			EngineState: engineState,
			Uptime:      formattedUptime,
		}

		return engineStatus
	} else {
		// informix is offline
		engineStatus := EngineStatus{
			EngineState: "Offline",
			Uptime:      "00:00:00",
		}

		return engineStatus
	}
}

func ExecuteSQL(sql string, database string) (bool, string) {
	var sqlResponse = command.RunCommand(fmt.Sprintf(". /u/data/environment; dbaccess %s << ENDINS\n%s\nENDINS", database, sql))

	if sqlResponse.Err != nil || sqlResponse.Retcode != 0 {
		// log error
		return false, sqlResponse.Stderr
	}

	return true, sqlResponse.Stdout
}
