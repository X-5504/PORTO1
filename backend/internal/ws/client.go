// Overtake — Speed Tracker & Trip Ranking App
// SPDX-License-Identifier: UNLICENSED

package ws

import (
	"log/slog"
	"sync"
	"time"

	"github.com/gorilla/websocket"
)

const (
	writeWait      = 10 * time.Second
	pongWait       = 60 * time.Second
	pingPeriod     = (pongWait * 9) / 10
	maxMessageSize = 4096
	sendBufferSize = 32
)

type Client struct {
	Hub        *Hub
	Conn       *websocket.Conn
	Send       chan LocationFrame
	UserID     string
	GroupID    string
	log        *slog.Logger
	sendOnce   sync.Once
	socketOnce sync.Once
}

func NewClient(hub *Hub, conn *websocket.Conn, userID string, groupID string, log *slog.Logger) *Client {
	return &Client{
		Hub:     hub,
		Conn:    conn,
		Send:    make(chan LocationFrame, sendBufferSize),
		UserID:  userID,
		GroupID: groupID,
		log:     log,
	}
}

func (c *Client) ReadPump() {
	defer func() {
		c.Hub.Unregister(c)
		c.CloseSocket()
	}()

	c.Conn.SetReadLimit(maxMessageSize)
	_ = c.Conn.SetReadDeadline(time.Now().Add(pongWait))
	c.Conn.SetPongHandler(func(string) error {
		return c.Conn.SetReadDeadline(time.Now().Add(pongWait))
	})

	for {
		var frame LocationFrame
		if err := c.Conn.ReadJSON(&frame); err != nil {
			if c.log != nil && !websocket.IsCloseError(err, websocket.CloseNormalClosure, websocket.CloseGoingAway) {
				c.log.Warn("cruise read closed", slog.String("error", err.Error()), slog.String("group_id", c.GroupID), slog.String("user_id", c.UserID))
			}
			return
		}
		frame.GroupID = c.GroupID
		frame.UserID = c.UserID
		if !frame.Validate() {
			if c.log != nil {
				c.log.Warn("discarded malformed cruise frame", slog.String("group_id", c.GroupID), slog.String("user_id", c.UserID))
			}
			continue
		}
		c.Hub.Broadcast(frame)
	}
}

func (c *Client) WritePump() {
	ticker := time.NewTicker(pingPeriod)
	defer func() {
		ticker.Stop()
		c.CloseSocket()
	}()

	for {
		select {
		case frame, ok := <-c.Send:
			_ = c.Conn.SetWriteDeadline(time.Now().Add(writeWait))
			if !ok {
				_ = c.Conn.WriteMessage(websocket.CloseMessage, []byte{})
				return
			}
			if err := c.Conn.WriteJSON(frame); err != nil {
				return
			}
		case <-ticker.C:
			_ = c.Conn.SetWriteDeadline(time.Now().Add(writeWait))
			if err := c.Conn.WriteMessage(websocket.PingMessage, nil); err != nil {
				return
			}
		}
	}
}

func (c *Client) CloseSend() {
	c.sendOnce.Do(func() {
		close(c.Send)
	})
}

func (c *Client) CloseSocket() {
	c.socketOnce.Do(func() {
		if c.Conn == nil {
			return
		}
		_ = c.Conn.Close()
	})
}
