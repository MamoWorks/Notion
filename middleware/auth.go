package middleware

import (
	"net/http"
	"strings"

	"notion-proxy/models"
	"notion-proxy/utils"

	"github.com/gin-gonic/gin"
)

var authLogger = utils.NewLogger("Auth")

// parseCookieToken 解析Cookie格式的Bearer token
func parseCookieToken(token string) *models.CookieData {
	parts := strings.Split(token, ":")
	if len(parts) != 3 {
		return nil
	}

	cookie := strings.TrimSpace(parts[0])
	userID := strings.TrimSpace(parts[1])
	spaceID := strings.TrimSpace(parts[2])

	if cookie == "" || userID == "" || spaceID == "" {
		return nil
	}

	// 自动补全token_v2前缀
	if !strings.Contains(cookie, "token_v2=") {
		cookie = "token_v2=" + cookie
	}

	return &models.CookieData{
		Cookie:  cookie,
		UserID:  userID,
		SpaceID: spaceID,
	}
}

// Authenticate Cookie认证中间件
func Authenticate() gin.HandlerFunc {
	return func(c *gin.Context) {
		authHeader := c.GetHeader("Authorization")
		if authHeader == "" {
			authHeader = c.GetHeader("authorization")
		}

		if authHeader == "" || !strings.HasPrefix(authHeader, "Bearer ") {
			c.JSON(http.StatusUnauthorized, models.ErrorResponse{
				Error: models.ErrorDetail{
					Message: "Authentication required. Please provide Bearer token in format: cookie:userId:spaceId",
					Type:    "authentication_error",
				},
			})
			c.Abort()
			return
		}

		token := strings.TrimPrefix(authHeader, "Bearer ")
		cookieData := parseCookieToken(token)

		if cookieData == nil {
			c.JSON(http.StatusUnauthorized, models.ErrorResponse{
				Error: models.ErrorDetail{
					Message: "Invalid token format. Expected format: cookie:userId:spaceId",
					Type:    "authentication_error",
				},
			})
			c.Abort()
			return
		}

		// 将cookie数据存储到上下文
		c.Set("cookieData", cookieData)
		c.Next()
	}
}
