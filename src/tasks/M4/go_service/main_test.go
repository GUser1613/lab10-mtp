package main

import (
    "bytes"
    "encoding/json"
    "net/http"
    "net/http/httptest"
    "testing"
)

func TestSum(t *testing.T) {
    router := setupRouter()
    payload, _ := json.Marshal(SumRequest{Numbers: []int{1, 2, 3}})

    req := httptest.NewRequest(http.MethodPost, "/sum", bytes.NewReader(payload))
    req.Header.Set("Content-Type", "application/json")
    w := httptest.NewRecorder()
    router.ServeHTTP(w, req)

    if w.Code != http.StatusOK {
        t.Fatalf("expected 200, got %d", w.Code)
    }

    var resp SumResponse
    if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
        t.Fatalf("invalid json: %v", err)
    }
    if resp.Sum != 6 {
        t.Fatalf("expected sum 6, got %d", resp.Sum)
    }
}

func TestProfileScore(t *testing.T) {
    router := setupRouter()
    payload := ProfileRequest{
        User:   UserInfo{ID: 10, Name: "Ivan"},
        Scores: []float64{4.0, 6.0},
    }
    body, _ := json.Marshal(payload)

    req := httptest.NewRequest(http.MethodPost, "/profile/score", bytes.NewReader(body))
    req.Header.Set("Content-Type", "application/json")
    w := httptest.NewRecorder()
    router.ServeHTTP(w, req)

    if w.Code != http.StatusOK {
        t.Fatalf("expected 200, got %d", w.Code)
    }

    var resp ProfileResponse
    if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
        t.Fatalf("invalid json: %v", err)
    }
    if resp.Score != 5.0 {
        t.Fatalf("expected score 5.0, got %v", resp.Score)
    }
}

func TestPing(t *testing.T) {
    router := setupRouter()

    req := httptest.NewRequest(http.MethodGet, "/ping", nil)
    w := httptest.NewRecorder()
    router.ServeHTTP(w, req)

    if w.Code != http.StatusOK {
        t.Fatalf("expected 200, got %d", w.Code)
    }

    var body map[string]any
    if err := json.Unmarshal(w.Body.Bytes(), &body); err != nil {
        t.Fatalf("invalid json: %v", err)
    }
    if body["message"] != "pong" {
        t.Fatalf("expected message pong, got %v", body["message"])
    }
    if _, ok := body["time"]; !ok {
        t.Fatalf("expected time field in response")
    }
}

func TestSumBadJSON(t *testing.T) {
    router := setupRouter()
    req := httptest.NewRequest(http.MethodPost, "/sum", bytes.NewBufferString("{bad json"))
    req.Header.Set("Content-Type", "application/json")
    w := httptest.NewRecorder()
    router.ServeHTTP(w, req)

    if w.Code != http.StatusBadRequest {
        t.Fatalf("expected 400, got %d", w.Code)
    }
}

func TestProfileScoreEmptyScores(t *testing.T) {
    router := setupRouter()
    payload := ProfileRequest{
        User:   UserInfo{ID: 1, Name: "Ivan"},
        Scores: []float64{},
    }
    body, _ := json.Marshal(payload)

    req := httptest.NewRequest(http.MethodPost, "/profile/score", bytes.NewReader(body))
    req.Header.Set("Content-Type", "application/json")
    w := httptest.NewRecorder()
    router.ServeHTTP(w, req)

    if w.Code != http.StatusBadRequest {
        t.Fatalf("expected 400, got %d", w.Code)
    }
}
