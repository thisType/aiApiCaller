package services

import (
	"aiApiCaller/internal/models"
	"aiApiCaller/internal/repository"
	"context"
	"errors"

	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

type UserService struct {
	UserRepoS repository.UserRepo
}

func GetUserService(userRepo *repository.UserRepo) *UserService {
	return &UserService{
		UserRepoS: *userRepo,
	}
}

func (uR *UserService) RegisterUser(ctx context.Context, phonenumber string, fname string, sname string, password string) (*models.User, error) {
	// send otp
	// register
	user, err := uR.UserRepoS.GetUserByPhoneNumber(ctx, phonenumber)

	if err != nil {
		if !errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("Something went wrong")
		}
	}

	if user == nil {
		user, err := uR.UserRepoS.RegisterUser(ctx, fname, sname, phonenumber, password)

		if err != nil {
			if errors.Is(err, repository.ErrPhonenumberAlreadyRegistered) {
				return nil, err
			}

			return nil, errors.New("Something went wrong! Please try again!")
		}

		return user, nil
	}

	if user.Verified {
		return nil, errors.New("PhoneNumber already registered!")
	}
	// send otp

	return nil, errors.New("User already registered!")

}

func (uR *UserService) LoginUser(ctx context.Context, phonenumber string, password string) (*models.User, error) {
	user, err := uR.UserRepoS.GetUserByPhoneNumber(ctx, phonenumber)

	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("Account doesnt exist!")
		}
		return nil, errors.New("Something went wrong! Try again")
	}

	if !user.Verified {
		return nil, errors.New("User account unverrified!")
	}
	if err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(password)); err != nil {
		return nil, errors.New("Invalid password!")
	}

	return user, nil

}
