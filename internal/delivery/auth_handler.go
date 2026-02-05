package delivery

import (
	"net/http"
	"service-auth/internal/service"
	"service-auth/pkg/utils"

	"github.com/gin-gonic/gin"
)

type LoginRequest struct {
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required"`
}

type AuthHandler struct {
	UserService *service.UserService
}

func NewAuthHandler(userSvc *service.UserService) *AuthHandler {
	return &AuthHandler{
		UserService: userSvc,
	}
}

// LoginHandler 登入並取得 Token
// @Summary      使用者登入
// @Description  透過 Email 與密碼進行驗證，成功後回傳 Access Token 與 Refresh Token
// @Tags         auth
// @Accept       json
// @Produce      json
// @Param        request  body      LoginRequest  true  "登入資訊"
// @Success      200      {object}  map[string]string "成功回傳 token"
// @Failure      401      {object}  map[string]string "帳號密碼錯誤"
// @Router       /auth/login [post]
func (d *AuthHandler) LoginHandler() gin.HandlerFunc {
	return func(c *gin.Context) {
		var req LoginRequest
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "格式錯誤"})
			return
		}

		user, err := d.UserService.Repo.FindUserByEmail(req.Email)
		if err != nil {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "帳號或密碼錯誤"})
			return
		}

		if !utils.CheckPasswordHash(req.Password, user.PasswordHash) {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "帳號或密碼錯誤"})
		}

		access, refresh, err := utils.GenerateToken(user)
		if err != nil {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "系統錯誤"})
		}

		c.JSON(http.StatusOK, gin.H{
			"access_token":  access,
			"refresh_token": refresh,
		})
	}
}

func (d *AuthHandler) GetProfileHandler() gin.HandlerFunc {
	return func(c *gin.Context) {
		userID := c.MustGet("userID").(int)
		c.JSON(200, gin.H{"message": "成功進入受保護 API", "user_id": userID})
	}
}
