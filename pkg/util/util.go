package util

import "my-gin-example/pkg/setting"

var jwtSecret []byte

func Setup() {
	jwtSecret = []byte(setting.AppSetting.JwtSecret)
}
