package routers

import (
	"github.com/gin-gonic/gin"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"

	_ "my-gin-example/docs"
	"my-gin-example/middleware/jwt"
	"my-gin-example/pkg/setting"
	"my-gin-example/routers/api"
	v1 "my-gin-example/routers/api/v1"
)

func InitRouter() *gin.Engine {
	r := gin.New()

	r.Use(gin.Logger())
	r.Use(gin.Recovery())

	gin.SetMode(setting.ServerSetting.RunMode)

	r.POST("/auth", api.GetAuth)
	r.POST("/upload", api.UploadImage)
	r.POST("/tags/export", v1.ExportTag)
	r.POST("/tags/import", v1.ImportTag)
	r.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))
	r.StaticFS("/upload/images", gin.Dir(setting.AppSetting.RuntimeRootPath+setting.AppSetting.ImageSavePath, false))
	r.StaticFS("/export", gin.Dir(setting.AppSetting.RuntimeRootPath+setting.AppSetting.ExportSavePath, false))
	r.StaticFS("/qrcode", gin.Dir(setting.AppSetting.RuntimeRootPath+setting.AppSetting.QrCodeSavePath, false))

	apiv1 := r.Group("/api/v1")
	apiv1.Use(jwt.JWT())
	{
		apiv1.GET("/tags", v1.GetTags)
		apiv1.POST("/tags", v1.AddTag)
		apiv1.PUT("/tags/:id", v1.EditTag)
		apiv1.DELETE("/tags/:id", v1.DeleteTag)

		apiv1.GET("/articles", v1.GetArticles)
		apiv1.GET("/articles/:id", v1.GetArticle)
		apiv1.POST("/articles", v1.AddArticle)
		apiv1.PUT("/articles/:id", v1.EditArticle)
		apiv1.DELETE("/articles/:id", v1.DeleteArticle)
		apiv1.POST("/articles/poster/generate", v1.GenerateArticlePoster)
	}

	return r
}
