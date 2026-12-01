package notifications

import (
	"testing"
	"time"
)

// Each person may send one test email a minute; others aren't held up by it.
func TestTestEmailOncePerMinute(t *testing.T) {
	now := time.Now()
	if !testAllowed("a", now) {
		t.Fatal("first test email refused")
	}
	if testAllowed("a", now.Add(30*time.Second)) {
		t.Fatal("second test email within a minute allowed")
	}
	if !testAllowed("b", now.Add(30*time.Second)) {
		t.Fatal("another person was held up")
	}
	if !testAllowed("a", now.Add(61*time.Second)) {
		t.Fatal("test email refused after a minute")
	}
}
