package jwt

import (
	"net/http"
	"time"

	"github.com/gin-gonic/gin"

	"my-gin-example/pkg/e"
	"my-gin-example/pkg/util"
)

func JWT() gin.HandlerFunc {
	return func(c *gin.Context) {
		token := c.Query("token")
		if token == "" {
			c.JSON(http.StatusUnauthorized, gin.H{
				"code": e.INVALID_PARAMS,
				"msg":  e.GetMsg(e.INVALID_PARAMS),
				"data": nil,
			})
			c.Abort()
			return
		}

		claims, err := util.ParseToken(token)
		if err != nil {
			c.JSON(http.StatusUnauthorized, gin.H{
				"code": e.ERROR_AUTH_CHECK_TOKEN_FAIL,
				"msg":  e.GetMsg(e.ERROR_AUTH_CHECK_TOKEN_FAIL),
				"data": nil,
			})
			c.Abort()
			return
		}

		if time.Now().Unix() > claims.ExpiresAt {
			c.JSON(http.StatusUnauthorized, gin.H{
				"code": e.ERROR_AUTH_CHECK_TOKEN_TIMEOUT,
				"msg":  e.GetMsg(e.ERROR_AUTH_CHECK_TOKEN_TIMEOUT),
				"data": nil,
			})
			c.Abort()
			return
		}

		c.Next()
	}
}
