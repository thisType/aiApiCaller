package services

import (
	"aiApiCaller/internal/models"
	"aiApiCaller/internal/repository"
	"context"
	"time"
	"uuid"
)

type SubscriptionService struct {
	SubscriptionRepo *repository.SubscriptionRepo
}

func GetSubscriptionService(repo *repository.SubscriptionRepo) *SubscriptionService {
	return &SubscriptionService{
		SubscriptionRepo: repo,
	}
}

func (s *SubscriptionService) CreateSubscription(ctx context.Context, userId uuid.UUID, planId uint) (*models.Subscription, error) {
	ctx_c, cancel := context.WithTimeout(ctx, time.Second*7)
	defer cancel()

	result, err := s.SubscriptionRepo.CreateSubscription(ctx_c, planId, userId)
	return result, err
}

func (s *SubscriptionService) GetPlans(ctx context.Context) (models.Plan, error) {
	items, err := s.GetPlans(ctx)
	return items, err
}
