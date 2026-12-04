package handlers

import (
	"aiApiCaller/internal/middleware"
	"aiApiCaller/internal/services"
	"net/http"
	"uuid"

	"github.com/gin-gonic/gin"
)

type SubscriptionHandler struct {
	SubscriptionService *services.SubscriptionService
}

func GetSubscriptonHandler(service *services.SubscriptionService) *SubscriptionHandler {
	return &SubscriptionHandler{
		SubscriptionService: service,
	}
}

type CreateSubscriptionRequest struct {
	PlanId uint `json:"planId"`
}

func (h *SubscriptionHandler) Create(c *gin.Context) {
	var req CreateSubscriptionRequest

	if err := c.BindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Invalid json",
		})
		return
	}

	id, exist := middleware.GetUserID(c)

	if exist {
		c.JSON(http.StatusUnauthorized, gin.H{
			"error": "Invalid credetials",
		})
		return
	}

	u_id, err := uuid.Parse(id)

	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{
			"error": "Invalid credetials",
		})
		return
	}

	subscription, err := h.SubscriptionService.CreateSubscription(c, u_id, req.PlanId)

	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{
			"error": err.Error()})
		return
	}

	c.JSON(http.StatusAccepted, subscription)

}

func (h *SubscriptionHandler) Plans(c *gin.Context) {

	items, err := h.SubscriptionService.GetPlans(c)

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.h{
			"error": err.Error(),
		})
		return
	}

	c.JSON(http.StatusAccepted, items)
}
