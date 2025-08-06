package logic

import (
	"context"
	"time"

	"school/app/user/internal/svc"
	"school/app/user/types/pb"
	"school/constants"
	"school/dao"
	"school/errors"
	"school/models"
	"school/pkg/db"
	"school/pkg/utils"

	"github.com/zeromicro/go-zero/core/logx"
)

type RegisterLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewRegisterLogic(ctx context.Context, svcCtx *svc.ServiceContext) *RegisterLogic {
	return &RegisterLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

// Register a new user
func (l *RegisterLogic) Register(ctx context.Context, req *pb.UserRegisterReq) (_ *pb.UserRegisterResp, e error) {
	cancel, ok, err := l.svcCtx.Dlock.GetLocker(ctx, constants.RedisUserOpLock+"Register:"+req.Item.GetUserName(), req.Item.GetUserName(), time.Second*3)
	if err != nil {
		logx.Error(err)
		return nil, err
	}

	if !ok {
		err = errors.NewCode(errors.ErrRepeatedRequest)
		logx.Error(err)
		return nil, err
	}

	defer cancel()

	tx := l.svcCtx.DB.Begin()
	defer db.TxCommit(tx, &e)

	ok, err = dao.NewUser(tx).IsExistName(ctx, req.Item.GetUserName())
	if err != nil {
		logx.Error(err)
		return nil, err
	}
	if ok {
		err = errors.NewCode(errors.ErrUserAlreadyRegistered)
		logx.Error(err)
		return nil, err
	}

	item := &models.User{
		Name: req.Item.GetUserName(),
		Pwd:  utils.HashPassword(req.Item.GetPwd()),
	}

	if err = dao.NewUser(tx).Create(ctx, item); err != nil {
		logx.Error(err)
		return nil, err
	}

	return &pb.UserRegisterResp{Id: item.ID}, nil
}
