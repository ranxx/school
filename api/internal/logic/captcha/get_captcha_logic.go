package captcha

import (
	"context"

	"school/api/internal/svc"
	"school/api/internal/types"
	"school/errors"

	"github.com/zeromicro/go-zero/core/logx"
)

type GetCaptchaLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewGetCaptchaLogic(ctx context.Context, svcCtx *svc.ServiceContext) *GetCaptchaLogic {
	return &GetCaptchaLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *GetCaptchaLogic) GetCaptcha(ctx context.Context) (resp *types.CaptchaResp, err error) {
	res, err := l.svcCtx.Captcha.GeneratePicCaptcha(ctx)
	if err != nil {
		return nil, errors.NewErrCode(errors.ErrGenerateCaptcha, err.Error())
	}

	return &types.CaptchaResp{
		CaptchaInfo: types.CaptchaInfo{
			ID:  res.ID,
			Img: res.Img,
		},
	}, nil
}
