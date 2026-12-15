package handlers

import (
	"ai-classroom/backend/services"
	"context"
	"database/sql"
	"github.com/gin-gonic/gin"
	"time"
)

// Routes inherit the existing authenticated API middleware. No user-triggered Firecrawl spending.
func RegisterCareerHubRoutes(group *gin.RouterGroup, db *sql.DB) {
	group.GET("/sources", func(c *gin.Context) { c.JSON(200, gin.H{"sources": services.CareerSources()}) })
	group.GET("/notices", func(c *gin.Context) {
		ctx, cancel := context.WithTimeout(c.Request.Context(), 5*time.Second)
		defer cancel()
		items, e := services.ListCareerNotices(ctx, db)
		if e != nil {
			c.JSON(503, gin.H{"error": "Collected notices unavailable; official directories are still available."})
			return
		}
		c.JSON(200, gin.H{"notices": items})
	})
	registerCareerPreferences(group, db)
	services.StartCareerCollector(db)
	services.StartPublicAPICollector(db)
	services.StartHybridCollector(db)
	services.StartCareerDetailsV5(db)
	services.StartCareerAIV6(db)
}
