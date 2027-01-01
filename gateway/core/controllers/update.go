package controllers

import (
	"log"
	"net/http"

	"github.com/abaldeweg/warehouse-server/gateway/update"
	"github.com/gin-gonic/gin"
)

// UpdateController struct for update controller.
type UpdateController struct {
	feedURL string
}

// NewUpdateController creates a new update controller reading the feed at feedURL.
func NewUpdateController(feedURL string) *UpdateController {
	return &UpdateController{feedURL: feedURL}
}

// News handles GET requests returning the news items of the update feed.
// If no feed URL is configured, an empty list is returned.
func (uc *UpdateController) News(c *gin.Context) {
	if uc.feedURL == "" {
		c.JSON(http.StatusOK, []update.Item{})
		return
	}

	items, err := update.Fetch(uc.feedURL)
	if err != nil {
		log.Printf("failed to load update feed: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"msg": "Internal Error"})
		return
	}

	c.JSON(http.StatusOK, items)
}
