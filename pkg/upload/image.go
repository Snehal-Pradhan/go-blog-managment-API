package upload

import (
	"fmt"
	"path"
	"strings"

	"my-gin-example/pkg/file"
	"my-gin-example/pkg/setting"
	"my-gin-example/pkg/util"
)

func GetImageFullUrl(name string) string {
	return setting.AppSetting.PrefixUrl + "/" + GetImagePath() + name
}

func GetImageName(name string) string {
	ext := path.Ext(name)
	fileName := strings.TrimSuffix(name, ext)
	return util.EncodeMD5(fileName) + ext
}

func GetImagePath() string {
	return setting.AppSetting.ImageSavePath
}

func GetImageFullPath() string {
	return setting.AppSetting.RuntimeRootPath + GetImagePath()
}

func CheckImageExt(fileName string) bool {
	ext := path.Ext(fileName)
	for _, allowExt := range strings.Split(setting.AppSetting.ImageAllowExts, ",") {
		if strings.EqualFold(ext, allowExt) {
			return true
		}
	}
	return false
}

func CheckImageSize(size int64) bool {
	return size <= int64(setting.AppSetting.ImageMaxSize)
}

func CheckImage(src string) error {
	if file.CheckNotExist(src) {
		return fmt.Errorf("file not found: %s", src)
	}
	if file.CheckPermission(src) {
		return fmt.Errorf("file permission denied: %s", src)
	}
	return nil
}
