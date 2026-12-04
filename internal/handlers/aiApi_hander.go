package handlers

import (
	"aiApiCaller/internal/middleware"
	"aiApiCaller/internal/repository"
	"aiApiCaller/internal/services"
	"errors"
	"log"
	"net/http"
	"uuid"

	"github.com/gin-gonic/gin"
)

type AiApiHandler struct {
	AiRequestService *services.AiRequestService
}

func GetAiApiHandler(service *services.AiRequestService) *AiApiHandler {
	return &AiApiHandler{
		AiRequestService: service,
	}
}

type PromptRequest struct {
	Prompt string `json:"prompt"`
}

func (h *AiApiHandler) PromptAi(c *gin.Context) {
	var req PromptRequest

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
	key := c.GetHeader("Idempotency-Key")
	if key == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Idempotency-Key is required"})
		return
	}

	record, err := h.AiRequestService.PromptApi(c, u_id, req.Prompt, key)

	switch {
	case errors.Is(err, repository.ErrIdempotencyConflict):
		c.JSON(http.StatusConflict, gin.H{"error": "key used for a different request"})
		return

	case errors.Is(err, repository.ErrRequestInProgress):
		c.JSON(http.StatusConflict, gin.H{"error": "request is still processing"})
		return

	case errors.Is(err, repository.ErrPreviousRequestFailed),
		errors.Is(err, repository.ErrGeminiRequest):
		c.JSON(http.StatusBadGateway, gin.H{"error": "AI request failed"})
		return

	case err != nil:
		log.Printf("AI request error: %v", err)
		c.JSON(http.StatusServiceUnavailable, gin.H{"error": "unable to complete request"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"id":       record.ID,
		"status":   record.Status,
		"response": record.Response,
	})

}
