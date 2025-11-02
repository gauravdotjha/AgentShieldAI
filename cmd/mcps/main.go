package main

import (
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
)

type Agent struct {
	ID       int       `json:"id"`
	Name     string    `json:"name"`
	Type     string    `json:"type"`
	Status   string    `json:"status"`
	LastSeen time.Time `json:"last_seen"`
}

var agents = []Agent{}

func main() {
	r := gin.Default()

	r.POST("/register", func(c *gin.Context) {
		var a Agent
		if err := c.ShouldBindJSON(&a); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		a.LastSeen = time.Now()
		a.Status = "active"
		agents = append(agents, a)
		c.JSON(200, gin.H{"message": "agent registered"})
	})

	r.GET("/status", func(c *gin.Context) {
		c.JSON(200, agents)
	})

	r.Static("/dashboard", "./web")
	r.Run(":8080")
}
