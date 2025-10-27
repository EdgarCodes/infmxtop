package monitorui

import (
	"fmt"
	"time"

	"github.com/gizak/termui/v3/widgets"
)

var CURRENTSERVER = ""

func GetHeader(connected bool) *widgets.Paragraph {
	// Required Header
	header := widgets.NewParagraph()
	currentTime := time.Now().Format("02/01/06 - 15:04:05")
	if connected {
		header.Text = fmt.Sprintf("[Informix TOP] %s, refresh=3secs (':quit' to quit) ( %s )", currentTime, CURRENTSERVER)
	} else {
		header.Text = fmt.Sprintf("[Informix TOP] %s, refresh=3secs (':quit' to quit) ( Not Connected )", currentTime)
	}

	header.Border = false

	return header
}

func UpdateHeader(connected bool, header *widgets.Paragraph) {
	currentTime := time.Now().Format("02/01/06 - 15:04:05")
	if connected {
		header.Text = fmt.Sprintf("[Informix TOP] %s, refresh=3secs (':quit' to quit) ( %s )", currentTime, CURRENTSERVER)
	} else {
		header.Text = fmt.Sprintf("[Informix TOP] %s, refresh=3secs (':quit' to quit) ( Not Connected )", currentTime)
	}
}
