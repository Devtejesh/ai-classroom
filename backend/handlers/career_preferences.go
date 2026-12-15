package handlers

import (
	"ai-classroom/backend/services"
	"context"
	"database/sql"
	"github.com/gin-gonic/gin"
	"net/http"
	"time"
)

func registerCareerPreferences(group *gin.RouterGroup, db *sql.DB) {
	// Never accept a user ID from a request body or query parameter.
	identity := func(c *gin.Context) (int64, bool) {
		v, ok := c.Get("user_id")
		id, valid := v.(int64)
		if !ok || !valid || id <= 0 {
			c.JSON(401, gin.H{"error": "Authentication required"})
			return 0, false
		}
		return id, true
	}
	group.GET("/preferences", func(c *gin.Context) {
		id, ok := identity(c)
		if !ok {
			return
		}
		ctx, cancel := context.WithTimeout(c.Request.Context(), 5*time.Second)
		defer cancel()
		p, saved, e := services.LoadJobPreferences(ctx, db, id)
		if e != nil {
			c.JSON(503, gin.H{"error": "Preferences unavailable"})
			return
		}
		c.JSON(200, gin.H{"preferences": p, "configured": saved})
	})
	group.PUT("/preferences", func(c *gin.Context) {
		id, ok := identity(c)
		if !ok {
			return
		}
		c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, 16<<10)
		var p services.JobPreferences
		if e := c.ShouldBindJSON(&p); e != nil {
			c.JSON(400, gin.H{"error": "Invalid preferences"})
			return
		}
		p, e := services.NormalizeJobPreferences(p)
		if e != nil {
			c.JSON(400, gin.H{"error": "Invalid preference limits"})
			return
		}
		ctx, cancel := context.WithTimeout(c.Request.Context(), 5*time.Second)
		defer cancel()
		if e = services.SaveJobPreferences(ctx, db, id, p); e != nil {
			c.JSON(503, gin.H{"error": "Unable to save preferences"})
			return
		}
		c.JSON(200, gin.H{"preferences": p, "configured": true})
	})
	group.GET("/my-jobs", func(c *gin.Context) {
		id, ok := identity(c)
		if !ok {
			return
		}
		ctx, cancel := context.WithTimeout(c.Request.Context(), 8*time.Second)
		defer cancel()
		p, saved, e := services.LoadJobPreferences(ctx, db, id)
		if e != nil {
			c.JSON(503, gin.H{"error": "Preferences unavailable"})
			return
		}
		jobs, e := services.ListPersonalJobs(ctx, db, p)
		if e != nil {
			c.JSON(503, gin.H{"error": "Recommendations unavailable"})
			return
		}
		c.JSON(200, gin.H{"jobs": jobs, "configured": saved})
	})
}
