package api

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"my-gin-example/pkg/app"
	"my-gin-example/pkg/e"
	"my-gin-example/pkg/util"
	"my-gin-example/service/auth_service"
)

type AuthForm struct {
	Username string `form:"username" valid:"Required;MaxSize(50)"`
	Password string `form:"password" valid:"Required;MaxSize(50)"`
}

func GetAuth(c *gin.Context) {
	appG := app.Gin{C: c}

	var form AuthForm
	httpCode, errCode := app.BindAndValid(c, &form)
	if errCode != e.SUCCESS {
		appG.Response(httpCode, errCode, nil)
		return
	}

	authService := auth_service.Auth{
		Username: form.Username,
		Password: form.Password,
	}

	ok, err := authService.Check()
	if err != nil {
		appG.Response(http.StatusInternalServerError, e.ERROR, nil)
		return
	}
	if !ok {
		appG.Response(http.StatusUnauthorized, e.ERROR_AUTH, nil)
		return
	}

	token, err := util.GenerateToken(form.Username, form.Password)
	if err != nil {
		appG.Response(http.StatusInternalServerError, e.ERROR_AUTH_TOKEN, nil)
		return
	}

	appG.Response(http.StatusOK, e.SUCCESS, map[string]string{
		"token": token,
	})
}
