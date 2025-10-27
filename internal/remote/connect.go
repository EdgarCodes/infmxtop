package remote

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/gorilla/websocket"
)

func WebsocketConnect(server string) (*websocket.Conn, error) {
	// Define the WebSocket server URL
	serverURL := fmt.Sprintf("ws://127.0.0.1:8080/ws?server=%s", server)

	// Create a custom dialer with timeout
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	dialer := websocket.Dialer{}

	// Connect to the WebSocket server
	conn, _, err := dialer.DialContext(ctx, serverURL, nil)
	if err != nil {
		return nil, fmt.Errorf("Error connecting to WebSocket server: %s", err)
	}

	// Read a response from the WebSocket
	conn.SetReadDeadline(time.Now().Add(10 * time.Second))
	_, response, err := conn.ReadMessage()
	if err != nil {
		return nil, fmt.Errorf("Error reading message from WebSocket: %s", err)
	}

	// Reset timeout
	conn.SetReadDeadline(time.Time{})

	var jsonRes map[string]interface{}

	// Unmarshal the JSON data into the map
	err = json.Unmarshal(response, &jsonRes)

	if err != nil {
		return nil, fmt.Errorf("Error decoding connect JSON: %s", err)
	}

	// // Access individual fields using type assertion
	status := jsonRes["status"].(string)

	if status == "connected" {
		return conn, nil
	}

	// Connect message was not received, fail connection
	return nil, fmt.Errorf("Did not receive connect message from API. Got response: %s.", status)
}
