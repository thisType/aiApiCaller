package handlers

import (
	"aiApiCaller/internal/auth"
	"aiApiCaller/internal/models"
	"aiApiCaller/internal/services"
	"errors"
	"fmt"
	"net/http"

	"github.com/gin-gonic/gin"
)

type SignInHandler struct {
	UserService *services.UserService
	JwtSecret   string
	Audience    string
	Issuerer    string
}

func GetSignInHandler(userService *services.UserService, jwtSecret string, audience string, issuerer string) *SignInHandler {
	return &SignInHandler{
		UserService: userService,
		JwtSecret:   jwtSecret,
		Audience:    audience,
		Issuerer:    issuerer,
	}
}

type LoginInput struct {
	PhoneNumber string `json:"phonenumber"`
	Password    string `json:"password"`
	CountryCode string `json:"countryCode"`
}

type LoginResponse struct {
	User  *models.User `json:"user"`
	Token string       `json:"token"`
}

type RegisterUser struct {
	FirstName   string `json:"firstName"`
	LastName    string `json:"lastName"`
	PhoneNumber string `json:"phoneNumber"`
	CountryCode string `json:"countryCode"`
	Password    string `json:"password"`
}

func (sH *SignInHandler) Register(c *gin.Context) {

	var req RegisterUser

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Invalid json format",
		})
		return
	}

	if req.FirstName == "" || req.LastName == "" {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Please provide full names",
		})
		return
	}

	if len(req.Password) < 6 {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Password must be 6 characters or more ",
		})
		return
	}

	if len(req.PhoneNumber) < 8 {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Invalid phonenumber",
		})
		return
	}

	user, err := sH.UserService.RegisterUser(c, fmt.Sprintf("%s%s", req.CountryCode, req.PhoneNumber), req.FirstName,
		req.LastName, req.Password)

	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": err.Error(),
		})
		return
	}

	token, err := auth.NewToken(sH.JwtSecret, sH.Audience, sH.Issuerer, user)

	if err != nil {
		c.JSON(http.StatusBadRequest,
			gin.H{
				"error": errors.New("Something went wrong!"),
			})
		return
	}

	res := LoginResponse{
		User:  user,
		Token: token,
	}

	c.JSON(http.StatusOK, res)
}

func (sH *SignInHandler) Login(c *gin.Context) {
	var req LoginInput

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest,
			gin.H{
				"error": "Invalid json format",
			})
		return
	}
	if req.CountryCode == "" {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Country Code required!",
		})
		return
	}
	if len(req.PhoneNumber) < 8 {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Invalid phonenumber",
		})
		return
	}

	if len(req.Password) < 6 {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Password must be 6 characters or more",
		})
		return
	}

	user, err := sH.UserService.LoginUser(c, fmt.Sprintf("%s%s", req.CountryCode, req.PhoneNumber), req.Password)

	if err != nil {
		c.JSON(http.StatusBadRequest,
			gin.H{
				"error": err.Error(),
			})
		return
	}

	token, err := auth.NewToken(sH.JwtSecret, sH.Audience, sH.Issuerer, user)

	if err != nil {
		c.JSON(http.StatusBadRequest,
			gin.H{
				"error": errors.New("Something went wrong!"),
			})
		return
	}

	res := LoginResponse{
		User:  user,
		Token: token,
	}

	c.JSON(http.StatusOK, res)

}
