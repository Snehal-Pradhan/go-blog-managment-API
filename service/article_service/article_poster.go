package article_service

import (
	"image"
	"image/draw"
	"image/jpeg"
	"os"

	"my-gin-example/pkg/file"
	"my-gin-example/pkg/qrcode"
)

type ArticlePoster struct {
	PosterName string
	*Article
	Qr *qrcode.QrCode
}

func NewArticlePoster(posterName string, article *Article, qr *qrcode.QrCode) *ArticlePoster {
	return &ArticlePoster{
		PosterName: posterName,
		Article:    article,
		Qr:         qr,
	}
}

func (a *ArticlePoster) Generate() (string, string, error) {
	fullPath := qrcode.GetQrCodePath()
	fileName, err := a.Qr.Encode()
	if err != nil {
		return "", "", err
	}

	return qrcode.GetQrCodeFullUrl(fileName), fullPath + fileName, nil
}

type Rect struct {
	X0 int
	Y0 int
	X1 int
	Y1 int
}

type Pt struct {
	X int
	Y int
}

type ArticlePosterBg struct {
	Name string
	*ArticlePoster
	*Rect
	*Pt
}

func NewArticlePosterBg(name string, ap *ArticlePoster, rect *Rect, pt *Pt) *ArticlePosterBg {
	return &ArticlePosterBg{
		Name:           name,
		ArticlePoster:  ap,
		Rect:           rect,
		Pt:             pt,
	}
}

func (a *ArticlePosterBg) DrawPoster(dst *image.RGBA, r *image.RGBA) error {
	draw.Draw(dst, dst.Bounds(), r, r.Bounds().Min, draw.Over)
	return nil
}

func (a *ArticlePosterBg) Generate() (string, string, error) {
	fullPath := qrcode.GetQrCodePath()

	qrFileName, err := a.Qr.Encode()
	if err != nil {
		return "", "", err
	}

	bgFile, err := os.Open(fullPath + qrFileName)
	if err != nil {
		return "", "", err
	}
	defer bgFile.Close()

	bgImage, err := jpeg.Decode(bgFile)
	if err != nil {
		return "", "", err
	}

	r := image.NewRGBA(bgImage.Bounds())
	draw.Draw(r, r.Bounds(), bgImage, bgImage.Bounds().Min, draw.Over)

	posterName := a.Name + "_poster.jpg"
	f, err := file.MustOpen(posterName, fullPath)
	if err != nil {
		return "", "", err
	}
	defer f.Close()

	if err := jpeg.Encode(f, r, nil); err != nil {
		return "", "", err
	}

	return qrcode.GetQrCodeFullUrl(posterName), fullPath + posterName, nil
}
