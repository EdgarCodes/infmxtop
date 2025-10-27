package utils

import (
	"strings"

	ui "github.com/gizak/termui/v3"
	"github.com/gizak/termui/v3/widgets"
)

// Helper function to insert a character at a specific position in a string
func InsertAt(str string, index int, value string) string {
	if index < 0 || index > len(str) {
		return str
	}
	return str[:index] + value + str[index:]
}

// Helper function to delete a character at a specific position in a string
func DeleteAt(str string, index int) string {
	if index < 0 || index >= len(str) {
		return str
	}
	return str[:index] + str[index+1:]
}

// Helper function to update the command bar with the cursor position
func UpdateCommandBar(bar *widgets.Paragraph, buffer string, cursorPos int) {
	// Validate cursorPos
	if cursorPos < 0 || cursorPos > len(buffer) {
		return // Handle invalid cursor position
	}

	var highlighted string
	if cursorPos < len(buffer) {
		// Highlight the character at cursorPos
		highlighted = buffer[:cursorPos] + "[" + buffer[cursorPos:cursorPos+1] + "](bg:white,fg:black)" + buffer[cursorPos+1:]
	} else {
		// Cursor is at the end of the buffer
		highlighted = buffer + "█"
	}

	// Update the paragraph text
	bar.Text = highlighted
	ui.Render(bar)
}

// Helper function to update the command bar with the cursor position
func UpdateLoginList(list *widgets.List, listPos int, buffer string, cursorPos int) {
	// Validate cursorPos
	if cursorPos < 0 || cursorPos > len(buffer) {
		return // Handle invalid cursor position
	}

	password := false

	if listPos == 2 { // this is the position of the password input
		password = true
	}

	display := buffer
	if password {
		display = strings.Repeat("*", len(buffer))
	}

	var highlighted string
	if cursorPos < len(display) {
		// Highlight the character at cursorPos
		highlighted = display[:cursorPos] + "[" + display[cursorPos:cursorPos+1] + "](bg:white,fg:black)" + display[cursorPos+1:]
	} else {
		// Cursor is at the end of the buffer
		highlighted = display + "█"
	}

	// Update the paragraph text
	list.Rows[listPos] = highlighted
	ui.Render(list)
}
