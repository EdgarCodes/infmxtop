package utils

import (
	"sync"

	"github.com/gorilla/websocket"
)

type WSClient struct {
	Conn    *websocket.Conn
	ReqMu   sync.Mutex // serialize full request/response
	WriteMu sync.Mutex // serialize writes if you ever split read/write loops
}

func (w *WSClient) Request(msg string) ([]byte, error) {
	w.ReqMu.Lock()
	defer w.ReqMu.Unlock()

	w.WriteMu.Lock()
	err := w.Conn.WriteMessage(websocket.TextMessage, []byte(msg))
	w.WriteMu.Unlock()
	if err != nil {
		return nil, err
	}

	_, resp, err := w.Conn.ReadMessage()
	return resp, err
}
