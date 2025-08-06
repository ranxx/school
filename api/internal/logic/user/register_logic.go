package user

import (
	"context"

	"school/api/internal/svc"
	"school/api/internal/types"
	"school/app/user/types/pb"
	"school/dao"
	"school/errors"

	"github.com/zeromicro/go-zero/core/logx"
)

type RegisterLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewRegisterLogic(ctx context.Context, svcCtx *svc.ServiceContext) *RegisterLogic {
	return &RegisterLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *RegisterLogic) Register(ctx context.Context, req *types.RegisterReq) error {
	if !l.svcCtx.Captcha.Verify(ctx, req.CaptchaId, req.Captcha) {
		err := errors.NewErrCode(errors.ErrCaptchaIncorrect, "验证码错误")
		logx.Error(err)
		return err
	}

	ok, err := dao.NewUser(l.svcCtx.Postgres).IsExistName(ctx, req.Username)
	if err != nil {
		logx.Error(err)
		return err
	}
	if ok {
		err := errors.NewErrCode(errors.ErrUserAlreadyRegistered, "用户名已注册")
		logx.Error(err)
		return err
	}

	resp, err := l.svcCtx.UserRPC.Register(ctx, &pb.UserRegisterReq{
		Item: &pb.User{
			UserName: &req.Username,
			Pwd:      &req.Password,
		},
	})
	if err != nil {
		logx.Error(err)
		return err
	}
	_ = resp

	return nil
}
