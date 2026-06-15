// Overtake — Speed Tracker & Trip Ranking App
// SPDX-License-Identifier: UNLICENSED

package ws

import (
	"testing"
	"time"

	"github.com/shopspring/decimal"
)

func TestHubBroadcastCorrectness(t *testing.T) {
	hub := NewHub(nil)
	sender := testClient(hub, "group-a", "sender", 1)
	receiver := testClient(hub, "group-a", "receiver", 1)
	otherGroup := testClient(hub, "group-b", "other", 1)

	hub.add(sender)
	hub.add(receiver)
	hub.add(otherGroup)

	frame := validFrame("group-a", "sender")
	hub.broadcast(frame)

	assertFrameReceived(t, receiver, frame)
	assertNoFrame(t, sender)
	assertNoFrame(t, otherGroup)
}

func TestHubDropsFullSendBuffer(t *testing.T) {
	hub := NewHub(nil)
	sender := testClient(hub, "group-a", "sender", 1)
	full := testClient(hub, "group-a", "full", 1)
	full.Send <- validFrame("group-a", "someone-else")

	hub.add(sender)
	hub.add(full)
	hub.broadcast(validFrame("group-a", "sender"))

	if _, ok := hub.groups["group-a"][full]; ok {
		t.Fatal("full client should be removed from the group")
	}
}

func TestLocationFrameValidateRejectsMalformedPayload(t *testing.T) {
	frame := validFrame("group-a", "sender")
	frame.Lat = decimal.RequireFromString("91.000000")
	if frame.Validate() {
		t.Fatal("frame with invalid latitude should be rejected")
	}
}

func testClient(hub *Hub, groupID string, userID string, buffer int) *Client {
	return &Client{
		Hub:     hub,
		Send:    make(chan LocationFrame, buffer),
		GroupID: groupID,
		UserID:  userID,
	}
}

func validFrame(groupID string, userID string) LocationFrame {
	return LocationFrame{
		GroupID:    groupID,
		UserID:     userID,
		Lat:        decimal.RequireFromString("-6.208750"),
		Lng:        decimal.RequireFromString("106.845627"),
		SpeedKmh:   decimal.RequireFromString("40.00"),
		HeadingDeg: decimal.RequireFromString("180.00"),
		Timestamp:  time.Now().UTC().UnixMilli(),
	}
}

func assertFrameReceived(t *testing.T, client *Client, want LocationFrame) {
	t.Helper()
	select {
	case got := <-client.Send:
		if got.UserID != want.UserID || got.GroupID != want.GroupID {
			t.Fatalf("received frame = %+v, want %+v", got, want)
		}
	default:
		t.Fatal("expected frame but channel was empty")
	}
}

func assertNoFrame(t *testing.T, client *Client) {
	t.Helper()
	select {
	case got := <-client.Send:
		t.Fatalf("unexpected frame received: %+v", got)
	default:
	}
}
