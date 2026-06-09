package api

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"my-gin-example/pkg/app"
	"my-gin-example/pkg/e"
	"my-gin-example/pkg/upload"
)

func UploadImage(c *gin.Context) {
	appG := app.Gin{C: c}

	_, image, err := c.Request.FormFile("image")
	if err != nil {
		appG.Response(http.StatusBadRequest, e.INVALID_PARAMS, nil)
		return
	}

	if image == nil {
		appG.Response(http.StatusBadRequest, e.INVALID_PARAMS, nil)
		return
	}

	if !upload.CheckImageExt(image.Filename) {
		appG.Response(http.StatusBadRequest, e.ERROR_UPLOAD_CHECK_IMAGE_FORMAT, nil)
		return
	}

	if !upload.CheckImageSize(image.Size) {
		appG.Response(http.StatusBadRequest, e.ERROR_UPLOAD_CHECK_IMAGE_FORMAT, nil)
		return
	}

	imageName := upload.GetImageName(image.Filename)
	fullPath := upload.GetImageFullPath()
	src := fullPath + imageName

	if err := c.SaveUploadedFile(image, src); err != nil {
		appG.Response(http.StatusInternalServerError, e.ERROR_UPLOAD_SAVE_IMAGE_FAIL, nil)
		return
	}

	appG.Response(http.StatusOK, e.SUCCESS, map[string]string{
		"image_url":  upload.GetImageFullUrl(imageName),
		"image_save": src,
	})
}
