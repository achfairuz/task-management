package controllers

import (
	"task-management/config"
	"task-management/dto/auth"
	"task-management/models"
	"task-management/utils"

	"github.com/gin-gonic/gin"
	"golang.org/x/crypto/bcrypt"
)

// Register godoc
// @Summary Register user baru
// @Description Mendaftarkan user baru ke sistem
// @Tags Auth
// @Accept json
// @Produce json
// @Param request body auth.RegisterDTO true "Data registrasi user"
// @Success 201 {object} map[string]string
// @Failure 400 {object} map[string]string
// @Failure 500 {object} map[string]string
// @Router /auth/register [post]
func Register(c *gin.Context) {
	var req auth.RegisterDTO
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(400, gin.H{
			"message": "invalid request",
		})
		return
	}

	hash, err := bcrypt.GenerateFromPassword(
		[]byte(req.Password),
		bcrypt.DefaultCost,
	)
	if err != nil {
		c.JSON(500, gin.H{
			"message": "failed to hash password",
		})
		return
	}

	user := models.User{
		Name:     req.Name,
		Email:    req.Email,
		Password: string(hash),
	}

	result := config.DB.Create(&user)

	if result.Error != nil {
		c.JSON(500, gin.H{
			"message": "failed to create user",
		})
		return
	}

	c.JSON(201, gin.H{
		"message": "user created successfully",
	})
}

// Login godoc
// @Summary Login user
// @Description Login dengan email dan password untuk mendapatkan token JWT
// @Tags Auth
// @Accept json
// @Produce json
// @Param request body auth.LoginDto true "Kredensial login"
// @Success 200 {object} map[string]string
// @Failure 400 {object} map[string]string
// @Failure 401 {object} map[string]string
// @Router /auth/login [post]
func Login(c *gin.Context) {
	var req auth.LoginDto
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(400, gin.H{
			"message": "invalid request",
		})
		return
	}

	var user models.User
	result := config.DB.Where("email = ?", req.Email).First(&user)
	if result.Error != nil {
		c.JSON(401, gin.H{
			"message": "invalid email or password",
		})
		return
	}

	err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(req.Password))
	if err != nil {
		c.JSON(401, gin.H{
			"message": "invalid email or password",
		})
		return
	}
	token, err := utils.GenerateToken(user.ID.String())
	if err != nil {
		c.JSON(500, gin.H{
			"message": "failed to generate token",
		})
		return
	}

	c.JSON(200, gin.H{
		"message": "login successful",
		"token":   token,
	})

}
