package logic

import (
	"context"

	"tianji/app/user/api/internal/svc"
	"tianji/app/user/api/internal/types"
	"tianji/app/user/model"
	"tianji/pkg/crypto"
	"tianji/pkg/errcode"
	"tianji/pkg/snowflake"

	"github.com/zeromicro/go-zero/core/logx"
)

type RegisterStudentLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewRegisterStudentLogic(ctx context.Context, svcCtx *svc.ServiceContext) *RegisterStudentLogic {
	return &RegisterStudentLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

// RegisterStudent 学员注册，对齐 Java UserServiceImpl.addUserByPhone
// 流程：验证码校验（暂缺）→ 手机号查重 → bcrypt 加密 → 新增用户（username=手机号）
func (l *RegisterStudentLogic) RegisterStudent(req *types.StudentFormDTO) error {
	// TODO: 接入验证码服务后，校验 req.Code

	// 1. 手机号查重
	if _, err := l.svcCtx.UserModel.FindOneByCellPhone(l.ctx, req.CellPhone); err == nil {
		return errcode.ErrPhoneAlreadyExists
	}

	// 2. 加密密码
	hash, err := crypto.HashPassword(req.Password)
	if err != nil {
		return err
	}

	// 3. 新增用户（学员 type=2，username 默认手机号）
	u := &model.User{
		Id:        snowflake.Next(),
		Username:  req.CellPhone,
		CellPhone: req.CellPhone,
		Password:  hash,
		Type:      2, // 2-普通学员
		Status:    1, // 1-正常
	}
	if _, err := l.svcCtx.UserModel.Insert(l.ctx, u); err != nil {
		return err
	}
	return nil
}
