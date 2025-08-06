package user

import (
	"context"
	"time"

	"school/api/internal/middleware"
	"school/api/internal/svc"
	"school/api/internal/types"
	"school/dao"
	"school/errors"
	"school/pkg/token"

	"github.com/zeromicro/go-zero/core/logx"
)

type LoginLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewLoginLogic(ctx context.Context, svcCtx *svc.ServiceContext) *LoginLogic {
	return &LoginLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *LoginLogic) Login(ctx context.Context, req *types.LoginReq) (resp *types.LoginResp, err error) {
	if !l.svcCtx.Captcha.Verify(ctx, req.CaptchaId, req.Captcha) {
		err := errors.NewErrCode(errors.ErrCaptchaIncorrect, "验证码错误")
		logx.Error(err)
		return nil, err
	}
	defer func() {
		if err == nil {
			l.svcCtx.Captcha.Del(ctx, req.CaptchaId)
		}
	}()

	item, err := dao.NewUser(l.svcCtx.Postgres).Get(ctx, req.Username)
	if err != nil {
		logx.Error(err)
		return nil, err
	}

	tokenStr, err := token.GenerateToken(l.svcCtx.Config.Auth.AccessSecret, *item)
	if err != nil {
		logx.Error(err)
		return nil, err
	}

	if err = middleware.SetToken(ctx, tokenStr, l.svcCtx.Config.Auth.AccessExpire); err != nil {
		logx.Error(err)
		return nil, err
	}

	return &types.LoginResp{
		LoginInfo: types.LoginInfo{
			UserId: item.GetID(),
			Token:  tokenStr,
			Expire: uint64(time.Now().Unix() + l.svcCtx.Config.Auth.AccessExpire),
		},
	}, nil
}
