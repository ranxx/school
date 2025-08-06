package captcha

import (
	"context"
	"image/color"
	"math/rand/v2"
	"time"

	"github.com/mojocn/base64Captcha"
	"github.com/redis/go-redis/v9"
)

var (
	prefixs    = []string{"c3_", "4w3_", "dsa_", "dnfp3r_", "sdfgb3_", "sd2_"}
	picCaptcha = &base64Captcha.DriverString{
		Height:  50,
		Width:   140,
		Source:  "0123456789",
		Length:  4,
		BgColor: &color.RGBA{R: 255, G: 255, B: 255, A: 0},
	}
)

type PicCaptcha struct {
	ID  string
	Img string
}

func getPicKey(id string) string {
	return "_pic_captch_" + id
}

type Captchaer interface {
	GeneratePicCaptcha(ctx context.Context) (res *PicCaptcha, err error)

	Verify(ctx context.Context, id, answer string) bool

	Del(ctx context.Context, id string)
}

type captcha struct {
	rds redis.UniversalClient
}

func NewCaptcha(rds redis.UniversalClient) Captchaer {
	return &captcha{
		rds: rds,
	}
}

func (c *captcha) GeneratePicCaptcha(ctx context.Context) (res *PicCaptcha, err error) {
	id, content, answer := picCaptcha.GenerateIdQuestionAnswer()
	item, err := picCaptcha.DrawCaptcha(content)
	if err != nil {
		return nil, err
	}
	prefix := prefixs[rand.IntN(len(prefixs))]
	res = &PicCaptcha{}
	res.ID = prefix + id
	res.Img = item.EncodeB64string()
	err = c.rds.Set(ctx, getPicKey(res.ID), answer, 5*time.Minute).Err()
	return res, err
}

func (c *captcha) Verify(ctx context.Context, id, answer string) bool {
	expect, err := c.rds.Get(ctx, getPicKey(id)).Result()
	if err != nil {
		return false
	}

	return expect == answer
}

func (c *captcha) Del(ctx context.Context, id string) {
	c.rds.Del(ctx, getPicKey(id))
}
