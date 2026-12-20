// Code scaffolded by goctl. Safe to edit.
// goctl 1.11.0

package logic

import (
	"context"

	"tianji/app/user/api/internal/svc"
	"tianji/app/user/api/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type QueryTeacherPageLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewQueryTeacherPageLogic(ctx context.Context, svcCtx *svc.ServiceContext) *QueryTeacherPageLogic {
	return &QueryTeacherPageLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *QueryTeacherPageLogic) QueryTeacherPage(req *types.UserPageQuery) (resp *types.TeacherPageDTO, err error) {
	// todo: add your logic here and delete this line

	return
}
