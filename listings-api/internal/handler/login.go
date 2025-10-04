package handler

import (
	"net/http"

	"github.com/gofiber/fiber/v2"
	httpdto "github.com/pedrost/steam-market/listings-api/internal/http"
	"github.com/pedrost/steam-market/listings-api/internal/usecase/login"
)

type LoginHandler struct {
	LoginUsecase login.LoginUsecase
}

func NewLoginHandler(loginUsecase login.LoginUsecase) *LoginHandler {
	return &LoginHandler{
		LoginUsecase: loginUsecase,
	}
}

func (lc *LoginHandler) Login(c *fiber.Ctx) error {
	var request login.LoginRequest

	if err := c.BodyParser(&request); err != nil {
		return c.Status(http.StatusBadRequest).JSON(httpdto.ErrorResponse{Message: err.Error()})
	}

	_, err := lc.LoginUsecase.GetUserByEmail(c.Context(), request.Email)
	if err != nil {
		return c.Status(http.StatusNotFound).JSON(httpdto.ErrorResponse{Message: "User not found"})
	}

	response, err := lc.LoginUsecase.Login(c.Context(), &request)
	if err != nil {
		return c.Status(http.StatusUnauthorized).JSON(httpdto.ErrorResponse{Message: err.Error()})
	}

	return c.Status(http.StatusOK).JSON(response)
}
