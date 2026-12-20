// Code scaffolded by goctl. Safe to edit.
// goctl 1.11.0

package logic

import (
	"context"

	"tianji/app/user/api/internal/svc"
	"tianji/app/user/api/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type QueryStudentPageLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewQueryStudentPageLogic(ctx context.Context, svcCtx *svc.ServiceContext) *QueryStudentPageLogic {
	return &QueryStudentPageLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *QueryStudentPageLogic) QueryStudentPage(req *types.UserPageQuery) (resp *types.StudentPageDTO, err error) {
	// todo: add your logic here and delete this line

	return
}
