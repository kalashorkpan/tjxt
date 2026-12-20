// Code scaffolded by goctl. Safe to edit.
// goctl 1.11.0

package logic

import (
	"context"

	"tianji/app/user/api/internal/svc"
	"tianji/app/user/api/internal/types"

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

func (l *RegisterStudentLogic) RegisterStudent(req *types.StudentFormDTO) error {
	// todo: add your logic here and delete this line

	return nil
}
