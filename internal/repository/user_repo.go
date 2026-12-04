package repository

import (
	"aiApiCaller/internal/models"
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

type UserRepo struct {
	DB *gorm.DB
}

var (
	ErrPhonenumberAlreadyRegistered = errors.New("PhoneNumber already registered!")
)

func GetUserRepo(db *gorm.DB) *UserRepo {
	return &UserRepo{
		DB: db,
	}
}

func (uR *UserRepo) RegisterUser(ctx context.Context, fname string, sname string, phonenumber string, password string) (*models.User, error) {

	ctx, cl := context.WithTimeout(ctx, time.Second*5)
	defer cl()

	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return nil, fmt.Errorf("failed to secure password: %w", err)
	}

	var user models.User = models.User{
		FirstName:   fname,
		LastName:    sname,
		PhoneNumber: phonenumber,
		Password:    string(hash),
		Verified:    true,
	}

	err = uR.DB.Transaction(func(tx *gorm.DB) error {
		// Use Generics API inside the transaction

		result := gorm.WithResult()

		if err = gorm.G[models.User](uR.DB, result).Create(ctx, &user); err != nil {
			// 2. Check if GORM translated it to a duplicate key error

			// Return any other unforeseen database errors (e.g., connection issues)
			return err
		}

		// return nil will commit the whole transaction
		return nil
	})

	if err != nil {
		if errors.Is(err, gorm.ErrDuplicatedKey) {
			errStr := strings.ToLower(err.Error())

			// 3. Parse the message for the exact field names
			if strings.Contains(errStr, "phone_number") {
				return nil, ErrPhonenumberAlreadyRegistered
			}
		}
	}

	return &user, nil
}

func (uR *UserRepo) GetUserByPhoneNumber(ctx context.Context, phonenumber string) (*models.User, error) {

	ctx, cancel := context.WithTimeout(ctx, time.Second*5)
	defer cancel()

	user, err := gorm.G[models.User](uR.DB).Where("phone_number = ?", phonenumber).First(ctx)

	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, err
		}

		return nil, fmt.Errorf("Something went wrong")
	}
	return &user, nil

}
