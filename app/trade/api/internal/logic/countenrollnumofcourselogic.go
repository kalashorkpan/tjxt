// Code scaffolded by goctl. Safe to edit.
// goctl 1.11.0

package logic

import (
	"context"

	"tianji/app/trade/api/internal/svc"
	"tianji/app/trade/api/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type CountEnrollNumOfCourseLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewCountEnrollNumOfCourseLogic(ctx context.Context, svcCtx *svc.ServiceContext) *CountEnrollNumOfCourseLogic {
	return &CountEnrollNumOfCourseLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

// CountEnrollNumOfCourse 统计各课程报名人数。
func (l *CountEnrollNumOfCourseLogic) CountEnrollNumOfCourse(courseIdListStr string) (resp *types.EnrollNumMap, err error) {
	courseIds, err := parseIds(courseIdListStr)
	if err != nil {
		return nil, err
	}
	cntMap, err := l.svcCtx.OrderDetailModel.CountEnrollByCourseIds(l.ctx, courseIds)
	if err != nil {
		return nil, err
	}
	m := make(map[int64]int, len(cntMap))
	for k, v := range cntMap {
		m[k] = int(v)
	}
	return &types.EnrollNumMap{Map: m}, nil
}
