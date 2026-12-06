package routes

import (
	"os"
	"testing"
	"time"

	chatmessage "inspirate-consulting/internal/handlers/chat_message"
)

func TestMain(m *testing.M) {
	// Tests that call every route wait for each response to end, so don't
	// hold chat event streams open for the production 10 minutes (app.Test
	// gives up after 1 second).
	chatmessage.EventStreamMaxAge = 300 * time.Millisecond
	os.Exit(m.Run())
}
