package repository

import (
	"aiApiCaller/internal/models"
	"context"
	"errors"
	"fmt"
	"log"
	"time"
	"uuid"

	"github.com/redis/go-redis/v9"
	"gorm.io/gorm"
)

type SubscriptionRepo struct {
	DB    *gorm.DB
	Redis *redis.Client
}

func GetSubscriptionRepo(db *gorm.DB, client *redis.Client) *SubscriptionRepo {
	return &SubscriptionRepo{
		DB:    db,
		Redis: client,
	}
}

func subscriptionCacheKey(userID uuid.UUID) string {
	return "subscription:user:" + userID.String()
}

// CreateSubscription creates a user's subscription and attempts to cache
// its expiry. A cache-write failure does not undo the database insert.
func (r *SubscriptionRepo) CreateSubscription(
	ctx context.Context,
	planID uint,
	userID uuid.UUID,
) (*models.Subscription, error) {

	// 1. Find the selected plan.
	var plan models.Plan
	err := r.DB.WithContext(ctx).First(&plan, planID).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, fmt.Errorf("plan %d not found: %w", planID, err)
	}
	if err != nil {
		return nil, fmt.Errorf("load plan: %w", err)
	}

	// Exactly one duration must be positive.
	validDays := plan.DurationDays > 0 && plan.DurationMonths == 0
	validMonths := plan.DurationMonths > 0 && plan.DurationDays == 0
	if !validDays && !validMonths {
		return nil, fmt.Errorf("plan %d has an invalid duration", planID)
	}

	// 2. Calculate and save the subscription.
	now := time.Now().UTC()
	sub := models.Subscription{
		UserID:   userID,
		PlanID:   plan.ID,
		Status:   models.StatusActive,
		StartsAt: now,
		EndsAt:   now.AddDate(0, plan.DurationMonths, plan.DurationDays),
	}

	if err := r.DB.WithContext(ctx).Create(&sub).Error; err != nil {
		// For example, the unique user_id constraint can reject a duplicate.
		return nil, fmt.Errorf("create subscription: %w", err)
	}

	// 3. Cache the expiry. Keep the cache lifetime short so updates and
	// cancellations are eventually reflected even if invalidation fails.
	cacheTTL := 5 * time.Minute
	if remaining := time.Until(sub.EndsAt); remaining < cacheTTL {
		cacheTTL = remaining
	}

	if cacheTTL > 0 {
		err := r.Redis.Set(
			ctx,
			subscriptionCacheKey(userID),
			sub.EndsAt.Format(time.RFC3339Nano),
			cacheTTL,
		).Err()
		if err != nil {
			// The subscription was already saved. Don't report creation
			// as failed solely because the cache could not be populated.
			log.Printf("subscription created but cache write failed for %s: %v", userID, err)
		}
	}

	return &sub, nil
}

var (
	ErrNoSubscription         = errors.New("subscription not found")
	ErrSubscriptionInactive   = errors.New("subscription is inactive")
	ErrSubscriptionNotStarted = errors.New("subscription has not started")
	ErrSubscriptionExpired    = errors.New("subscription has expired")
)

const subscriptionCacheTTL = 5 * time.Minute

func (r *SubscriptionRepo) CheckSubscription(
	ctx context.Context,
	userID uuid.UUID,
) error {

	key := subscriptionCacheKey(userID)
	now := time.Now().UTC()

	// 1. Check the cache.
	cachedExpiry, err := r.Redis.Get(ctx, key).Result()

	switch {
	case err == nil:
		expiry, parseErr := time.Parse(time.RFC3339Nano, cachedExpiry)
		if parseErr == nil && now.Before(expiry) {
			// Only active subscriptions are written to the cache.
			return nil
		}

		// Expired or invalid cache data: consult the database.
		// It may have been renewed since this value was cached.

	case errors.Is(err, redis.Nil):
		// Cache miss: consult the database.

	default:
		// Policy: fall back to the database if Redis is unavailable.
		// If the request was canceled, stop instead.
		if ctx.Err() != nil {
			return ctx.Err()
		}
		log.Printf("subscription cache read failed for %s: %v", userID, err)
	}

	// 2. Load the authoritative subscription.
	var sub models.Subscription
	err = r.DB.WithContext(ctx).
		Where("user_id = ?", userID).
		First(&sub).Error

	switch {
	case errors.Is(err, gorm.ErrRecordNotFound):
		return ErrNoSubscription
	case err != nil:
		return fmt.Errorf("load subscription: %w", err)
	}

	// Recalculate the current time after the database query.
	now = time.Now().UTC()

	// 3. Validate status and dates.
	if sub.Status != models.StatusActive {
		return ErrSubscriptionInactive
	}
	if now.Before(sub.StartsAt) {
		return ErrSubscriptionNotStarted
	}
	if !now.Before(sub.EndsAt) {
		return ErrSubscriptionExpired
	}

	// 4. Cache only active subscriptions, never beyond their expiry.
	ttl := subscriptionCacheTTL
	if remaining := sub.EndsAt.Sub(now); remaining < ttl {
		ttl = remaining
	}

	if ttl > 0 {
		err := r.Redis.Set(
			ctx,
			key,
			sub.EndsAt.UTC().Format(time.RFC3339Nano),
			ttl,
		).Err()
		if err != nil {
			// The database confirmed access; a cache write failure does not
			// change that result. The next request can query the DB again.
			log.Printf("subscription cache write failed for %s: %v", userID, err)
		}
	}

	return nil
}

func (r *SubscriptionRepo) GetPlans(ctx context.Context) ([]models.Plan, error) {
	plans := make([]models.Plan, 0)

	c_ctx, cancel := context.WithTimeout(ctx, time.Second*7)
	defer cancel()

	if err := r.DB.WithContext(c_ctx).
		Order("id ASC").
		Find(&plans).Error; err != nil {
		return nil, fmt.Errorf("get plans: %w", err)
	}

	return plans, nil
}
