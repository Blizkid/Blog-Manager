package middleware

import (
	"blog-management/internal/response"
	"blog-management/utils"
	"github.com/gin-gonic/gin"
	"net/http"
	"slices"
	"strings"
)

var whiteList = []string{
	"/user/login",
	"/user/register",
}

const (
	bearerWord       string = "Bearer"
	authorizationKey string = "Authorization"
)

func AuthJWTMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		// 过滤一部分路由
		if slices.Contains(whiteList, c.FullPath()) {
			c.Next()
			return
		}
		authHeader := c.Request.Header.Get(authorizationKey)
		if authHeader == "" {
			response.Fail(c, http.StatusUnauthorized, -1, "token is missing")
			c.Abort()
			return
		}
		parts := strings.SplitN(authHeader, " ", 2) //例如：如果authHeader是"Bearer abc123"，分割后得到parts切片为["Bearer", "abc123"]
		if !(len(parts) == 2 && parts[0] == bearerWord) {
			response.Fail(c, http.StatusUnauthorized, -1, "token is invalid")
			c.Abort()
			return
		}
		mc, err := utils.ParseToken(parts[1])
		if err != nil {
			response.Fail(c, http.StatusUnauthorized, -1, "token is invalid")
			c.Abort()
			return
		}
		c.Set("userID", mc.UserID)
		c.Set("userName", mc.Username)
		c.Next()
	}
}
