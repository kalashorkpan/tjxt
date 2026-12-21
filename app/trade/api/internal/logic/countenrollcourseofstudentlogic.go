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

// CountEnrollCourseOfStudent 统计各学员报名课程数。
func (l *CountEnrollCourseOfStudentLogic) CountEnrollCourseOfStudent(studentIdsStr string) (resp *types.EnrollNumMap, err error) {
	studentIds, err := parseIds(studentIdsStr)
	if err != nil {
		return nil, err
	}
	cntMap, err := l.svcCtx.OrderDetailModel.CountEnrollByUserIds(l.ctx, studentIds)
	if err != nil {
		return nil, err
	}
	m := make(map[int64]int, len(cntMap))
	for k, v := range cntMap {
		m[k] = int(v)
	}
	return &types.EnrollNumMap{Map: m}, nil
}
