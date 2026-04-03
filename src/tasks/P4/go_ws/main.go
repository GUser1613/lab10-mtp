package main

import (
    "encoding/json"
    "log"
    "net/http"
    "sync"

    "github.com/gorilla/websocket"
)

type ChatMessage struct {
    User string `json:"user"`
    Text string `json:"text"`
}

type Client struct {
    conn *websocket.Conn
    send chan []byte
}

type Hub struct {
    mu      sync.Mutex
    clients map[*Client]struct{}
}

func NewHub() *Hub {
    return &Hub{clients: make(map[*Client]struct{})}
}

func (h *Hub) Add(c *Client) {
    h.mu.Lock()
    defer h.mu.Unlock()
    h.clients[c] = struct{}{}
}

func (h *Hub) Remove(c *Client) {
    h.mu.Lock()
    defer h.mu.Unlock()
    delete(h.clients, c)
}

func (h *Hub) Broadcast(message []byte) {
    h.mu.Lock()
    defer h.mu.Unlock()
    for c := range h.clients {
        select {
        case c.send <- message:
        default:
        }
    }
}

var upgrader = websocket.Upgrader{
    CheckOrigin: func(r *http.Request) bool { return true },
}

func formatMessage(user, text string) ([]byte, error) {
    msg := ChatMessage{User: user, Text: text}
    return json.Marshal(msg)
}

func serveWs(hub *Hub, w http.ResponseWriter, r *http.Request) {
    user := r.URL.Query().Get("name")
    if user == "" {
        user = "anonymous"
    }

    conn, err := upgrader.Upgrade(w, r, nil)
    if err != nil {
        return
    }

    client := &Client{conn: conn, send: make(chan []byte, 8)}
    hub.Add(client)

    go func() {
        defer func() {
            hub.Remove(client)
            _ = conn.Close()
        }()
        for {
            _, message, err := conn.ReadMessage()
            if err != nil {
                return
            }
            payload, err := formatMessage(user, string(message))
            if err != nil {
                continue
            }
            hub.Broadcast(payload)
        }
    }()

    for msg := range client.send {
        if err := conn.WriteMessage(websocket.TextMessage, msg); err != nil {
            return
        }
    }
}

func main() {
    hub := NewHub()

    http.HandleFunc("/ws", func(w http.ResponseWriter, r *http.Request) {
        serveWs(hub, w, r)
    })

    addr := ":8090"
    log.Printf("WebSocket chat listening on %s", addr)
    log.Fatal(http.ListenAndServe(addr, nil))
}
