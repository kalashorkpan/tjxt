// Code scaffolded by goctl. Safe to edit.
// goctl 1.11.0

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

type SaveUserLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewSaveUserLogic(ctx context.Context, svcCtx *svc.ServiceContext) *SaveUserLogic {
	return &SaveUserLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

// SaveUser 新增用户（员工/老师）。
func (l *SaveUserLogic) SaveUser(req *types.UserDTO) (resp int64, err error) {
	// 手机号/用户名查重
	if req.CellPhone != "" {
		if _, err := l.svcCtx.UserModel.FindOneByCellPhone(l.ctx, req.CellPhone); err == nil {
			return 0, errcode.ErrPhoneAlreadyExists
		}
	}
	if req.Username != "" {
		if _, err := l.svcCtx.UserModel.FindOneByUsername(l.ctx, req.Username); err == nil {
			return 0, errcode.New("用户名已存在")
		}
	}
	var hash string
	if req.Password != "" {
		hash, err = crypto.HashPassword(req.Password)
		if err != nil {
			return 0, err
		}
	}
	id := snowflake.Next()
	u := &model.User{
		Id:        id,
		Username:  req.Username,
		CellPhone: req.CellPhone,
		Password:  hash,
		Type:      int64(req.Type),
		Status:    1,
	}
	if _, err := l.svcCtx.UserModel.Insert(l.ctx, u); err != nil {
		return 0, errcode.ErrDbSave
	}
	return id, nil
}
