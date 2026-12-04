package services

import (
	"aiApiCaller/internal/models"
	"aiApiCaller/internal/repository"
	"context"
	"uuid"
)

type AiRequestService struct {
	ApiApiRepo *repository.AiApiRepo
}

func GetAiRequestService(repo *repository.AiApiRepo) *AiRequestService {
	return &AiRequestService{
		ApiApiRepo: repo,
	}
}

func (s *AiRequestService) PromptApi(ctx context.Context, userId uuid.UUID, prompt string, idem string) (*models.AIRequest, error) {
	res, err := s.ApiApiRepo.CreateAIRequest(ctx, userId, prompt, idem)
	return res, err
}
