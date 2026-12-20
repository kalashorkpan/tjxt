// Code scaffolded by goctl. Safe to edit.
// goctl 1.11.0

package logic

import (
	"context"

	"tianji/app/trade/api/internal/svc"
	"tianji/app/trade/api/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type CountEnrollCourseOfStudentLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewCountEnrollCourseOfStudentLogic(ctx context.Context, svcCtx *svc.ServiceContext) *CountEnrollCourseOfStudentLogic {
	return &CountEnrollCourseOfStudentLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *CountEnrollCourseOfStudentLogic) CountEnrollCourseOfStudent() (resp *types.EnrollNumMap, err error) {
	// todo: add your logic here and delete this line

	return
}
