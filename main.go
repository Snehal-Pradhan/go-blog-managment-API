package main

import (
	"fmt"

	"my-gin-example/models"
	"my-gin-example/pkg/gredis"
	"my-gin-example/pkg/logging"
	"my-gin-example/pkg/setting"
	"my-gin-example/pkg/util"
	"my-gin-example/routers"
)

func init() {
	setting.Setup()
	logging.Setup()
	models.Setup()
	util.Setup()
	gredis.Setup()
}

func main() {
	r := routers.InitRouter()
	r.Run(fmt.Sprintf(":%d", setting.ServerSetting.HttpPort))
}
