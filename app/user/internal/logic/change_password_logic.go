package logic

import (
	"context"

	"school/app/user/internal/svc"
	"school/app/user/types/pb"
	"school/dao"
	"school/pkg/token"
	"school/pkg/utils"

	"github.com/zeromicro/go-zero/core/logx"
)

type ChangePasswordLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewChangePasswordLogic(ctx context.Context, svcCtx *svc.ServiceContext) *ChangePasswordLogic {
	return &ChangePasswordLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

// ChangePassword password
func (l *ChangePasswordLogic) ChangePassword(ctx context.Context, req *pb.ChangePasswordReq) (*pb.ChangePasswordResp, error) {
	userID, err := token.GetUserIDFromRpcCtx(ctx)
	if err != nil {
		logx.Error(err)
		return nil, err
	}

	err = dao.NewUser(l.svcCtx.DB).Updates(ctx, userID, map[string]interface{}{
		"pwd": utils.HashPassword(req.New),
	})
	if err != nil {
		logx.Error(err)
		return nil, err
	}
	return &pb.ChangePasswordResp{}, nil
}
