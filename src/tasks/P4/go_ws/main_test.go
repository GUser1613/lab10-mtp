package main

import (
    "encoding/json"
    "testing"
)

func TestFormatMessage(t *testing.T) {
    data, err := formatMessage("Ivan", "hello")
    if err != nil {
        t.Fatalf("unexpected error: %v", err)
    }

    var msg ChatMessage
    if err := json.Unmarshal(data, &msg); err != nil {
        t.Fatalf("invalid json: %v", err)
    }
    if msg.User != "Ivan" {
        t.Fatalf("expected user Ivan, got %s", msg.User)
    }
    if msg.Text != "hello" {
        t.Fatalf("expected text hello, got %s", msg.Text)
    }
}
