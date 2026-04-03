package main

import (
    "embed"
    "net/http"
    "os"
    "time"

    "github.com/gin-gonic/gin"
)

//go:embed openapi.json docs.html
var docsFS embed.FS

type SumRequest struct {
    Numbers []int `json:"numbers" binding:"required"`
}

type SumResponse struct {
    Sum int `json:"sum"`
}

type ProfileRequest struct {
    User   UserInfo  `json:"user" binding:"required"`
    Scores []float64 `json:"scores" binding:"required"`
}

type UserInfo struct {
    ID   int    `json:"id" binding:"required"`
    Name string `json:"name" binding:"required"`
}

type ProfileResponse struct {
    UserID int     `json:"user_id"`
    Name   string  `json:"name"`
    Score  float64 `json:"score"`
}

func setupRouter() *gin.Engine {
    r := gin.Default()

    r.GET("/ping", func(c *gin.Context) {
        c.JSON(http.StatusOK, gin.H{
            "message": "pong",
            "time":    time.Now().UTC().Format(time.RFC3339),
        })
    })

    r.POST("/sum", func(c *gin.Context) {
        var req SumRequest
        if err := c.ShouldBindJSON(&req); err != nil {
            c.JSON(http.StatusBadRequest, gin.H{"error": "invalid json"})
            return
        }
        sum := 0
        for _, n := range req.Numbers {
            sum += n
        }
        c.JSON(http.StatusOK, SumResponse{Sum: sum})
    })

    r.POST("/profile/score", func(c *gin.Context) {
        var req ProfileRequest
        if err := c.ShouldBindJSON(&req); err != nil {
            c.JSON(http.StatusBadRequest, gin.H{"error": "invalid json"})
            return
        }
        if len(req.Scores) == 0 {
            c.JSON(http.StatusBadRequest, gin.H{"error": "scores must not be empty"})
            return
        }
        total := 0.0
        for _, s := range req.Scores {
            total += s
        }
        score := total / float64(len(req.Scores))
        c.JSON(http.StatusOK, ProfileResponse{
            UserID: req.User.ID,
            Name:   req.User.Name,
            Score:  score,
        })
    })

    r.GET("/openapi.json", func(c *gin.Context) {
        data, err := docsFS.ReadFile("openapi.json")
        if err != nil {
            c.JSON(http.StatusInternalServerError, gin.H{"error": "openapi not found"})
            return
        }
        c.Data(http.StatusOK, "application/json", data)
    })

    r.GET("/docs", func(c *gin.Context) {
        data, err := docsFS.ReadFile("docs.html")
        if err != nil {
            c.String(http.StatusInternalServerError, "docs not found")
            return
        }
        c.Data(http.StatusOK, "text/html; charset=utf-8", data)
    })

    return r
}

func main() {
    port := os.Getenv("GO_PORT")
    if port == "" {
        port = "8080"
    }

    r := setupRouter()
    if err := r.Run(":" + port); err != nil {
        panic(err)
    }
}
