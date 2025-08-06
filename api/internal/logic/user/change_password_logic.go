package user

import (
	"context"

	"school/api/internal/svc"
	"school/api/internal/types"
	"school/app/user/types/pb"

	"github.com/zeromicro/go-zero/core/logx"
)

type ChangePasswordLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewChangePasswordLogic(ctx context.Context, svcCtx *svc.ServiceContext) *ChangePasswordLogic {
	return &ChangePasswordLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *ChangePasswordLogic) ChangePassword(ctx context.Context, req *types.ChangePasswordReq) error {
	_, err := l.svcCtx.UserRPC.ChangePassword(ctx, &pb.ChangePasswordReq{
		New: req.NewPassword,
	})
	if err != nil {
		logx.Error(err)
		return err
	}
	// 修改密码之后删除token，重新登录
	return nil
}
