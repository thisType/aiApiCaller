package repository

import (
	"aiApiCaller/internal/models"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"
	"uuid"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"google.golang.org/genai"
)

type AiApiRepo struct {
	DB     *gorm.DB
	Gemini *genai.Client
	Model  string
}

func GetAiApiRepo(db *gorm.DB, model string, g *genai.Client) *AiApiRepo {
	return &AiApiRepo{
		DB:     db,
		Model:  model,
		Gemini: g,
	}
}

var (
	ErrIdempotencyConflict   = errors.New("idempotency key used for a different request")
	ErrRequestInProgress     = errors.New("request is still being processed")
	ErrPreviousRequestFailed = errors.New("previous request failed")
	ErrGeminiRequest         = errors.New("Gemini request failed")
)

// requestHash binds the key to the parameters that affect this request.
// Add other generation settings here if you introduce them later.
func requestHash(modelName, prompt string) (string, error) {
	data, err := json.Marshal(struct {
		Model  string `json:"model"`
		Prompt string `json:"prompt"`
	}{
		Model:  modelName,
		Prompt: prompt,
	})
	if err != nil {
		return "", err
	}

	sum := sha256.Sum256(data)
	return hex.EncodeToString(sum[:]), nil
}

func (r *AiApiRepo) CreateAIRequest(
	ctx context.Context,
	userID uuid.UUID,
	prompt string,
	idempotencyKey string,
) (*models.AIRequest, error) {

	if strings.TrimSpace(prompt) == "" {
		return nil, errors.New("prompt is required")
	}
	if idempotencyKey == "" || len(idempotencyKey) > 128 ||
		strings.TrimSpace(idempotencyKey) != idempotencyKey {
		return nil, errors.New("invalid idempotency key")
	}
	if r.Model == "" {
		return nil, errors.New("Gemini model is not configured")
	}

	hash, err := requestHash(r.Model, prompt)
	if err != nil {
		return nil, fmt.Errorf("hash request: %w", err)
	}

	record := &models.AIRequest{
		UserID:         userID,
		IdempotencyKey: idempotencyKey,
		RequestHash:    hash,
		Model:          r.Model,
		Prompt:         prompt,
		Status:         models.AIRequestPending,
	}

	// 1. Reserve this user/key pair in the database.
	insert := r.DB.WithContext(ctx).
		Clauses(clause.OnConflict{
			Columns: []clause.Column{
				{Name: "user_id"},
				{Name: "idempotency_key"},
			},
			DoNothing: true,
		}).
		Create(record)

	if insert.Error != nil {
		// The insert outcome can be uncertain after a timeout.
		// A retry must use the same idempotency key.
		return nil, fmt.Errorf("reserve AI request: %w", insert.Error)
	}

	if insert.RowsAffected == 0 {
		// 2. This key already exists. Never call Gemini again here.
		var existing models.AIRequest
		err := r.DB.WithContext(ctx).
			Where("user_id = ? AND idempotency_key = ?", userID, idempotencyKey).
			First(&existing).Error
		if err != nil {
			return nil, fmt.Errorf("load existing AI request: %w", err)
		}

		if existing.RequestHash != hash {
			return &existing, ErrIdempotencyConflict
		}

		switch existing.Status {
		case models.AIRequestSuccess:
			return &existing, nil
		case models.AIRequestPending:
			return &existing, ErrRequestInProgress
		case models.AIRequestFailed:
			return &existing, ErrPreviousRequestFailed
		default:
			return &existing, fmt.Errorf("unknown request status: %q", existing.Status)
		}
	}

	// 3. This caller owns the new record and may call Gemini.
	callCtx, cancel := context.WithTimeout(ctx, 20*time.Second)
	defer cancel()

	start := time.Now()
	result, callErr := r.Gemini.Models.GenerateContent(
		callCtx,
		r.Model,
		genai.Text(prompt),
		nil,
	)
	record.DurationMS = time.Since(start).Milliseconds()

	if callErr != nil {
		record.Status = models.AIRequestFailed
		record.ErrorCode = "provider_error"

		if errors.Is(callCtx.Err(), context.DeadlineExceeded) {
			record.ErrorCode = "provider_timeout"
		} else if errors.Is(callCtx.Err(), context.Canceled) {
			record.ErrorCode = "request_canceled"
		}
	} else if result == nil || result.Text() == "" {
		record.Status = models.AIRequestFailed
		record.ErrorCode = "empty_response"
		callErr = errors.New("Gemini returned no text")
	} else {
		record.Status = models.AIRequestSuccess
		record.Response = result.Text()
	}

	// 4. Persist the outcome even if the HTTP request was canceled.
	saveCtx, saveCancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer saveCancel()

	update := r.DB.WithContext(saveCtx).
		Model(&models.AIRequest{}).
		Where("id = ?", record.ID).
		Updates(map[string]interface{}{
			"status":      record.Status,
			"response":    record.Response,
			"error_code":  record.ErrorCode,
			"duration_ms": record.DurationMS,
		})

	if update.Error != nil {
		return record, fmt.Errorf("save AI request outcome: %w", update.Error)
	}
	if update.RowsAffected != 1 {
		return record, errors.New("AI request record was not updated")
	}

	if callErr != nil {
		return record, fmt.Errorf("%w: %v", ErrGeminiRequest, callErr)
	}

	return record, nil
}
