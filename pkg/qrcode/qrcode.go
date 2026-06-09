package qrcode

import (
	"image/jpeg"
	"os"

	"github.com/boombuler/barcode"
	"github.com/boombuler/barcode/qr"

	"my-gin-example/pkg/file"
	"my-gin-example/pkg/setting"
	"my-gin-example/pkg/util"
)

type QrCode struct {
	URL    string
	Width  int
	Height int
	Ext    string
}

func NewQrCode(url string, width, height int) *QrCode {
	return &QrCode{
		URL:    url,
		Width:  width,
		Height: height,
		Ext:    "jpg",
	}
}

func GetQrCodePath() string {
	return setting.AppSetting.RuntimeRootPath + setting.AppSetting.QrCodeSavePath
}

func GetQrCodeFullUrl(name string) string {
	return setting.AppSetting.PrefixUrl + "/" + setting.AppSetting.QrCodeSavePath + name
}

func GetQrCodeFileName(value string) string {
	return util.EncodeMD5(value)
}

func (q *QrCode) Encode() (string, error) {
	code, err := qr.Encode(q.URL, qr.M, qr.Auto)
	if err != nil {
		return "", err
	}

	code, err = barcode.Scale(code, q.Width, q.Height)
	if err != nil {
		return "", err
	}

	fileName := GetQrCodeFileName(q.URL) + "." + q.Ext
	fullPath := GetQrCodePath()

	if err := file.IsNotExistMkDir(fullPath); err != nil {
		return "", err
	}

	f, err := os.Create(fullPath + fileName)
	if err != nil {
		return "", err
	}
	defer f.Close()

	if err := jpeg.Encode(f, code, nil); err != nil {
		return "", err
	}

	return fileName, nil
}
