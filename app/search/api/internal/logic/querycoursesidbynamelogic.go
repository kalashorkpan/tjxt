// Code scaffolded by goctl. Safe to edit.
// goctl 1.11.0

package logic

import (
	"context"

	"github.com/zeromicro/go-zero/core/logx"
	"tianji/app/search/api/internal/svc"
)

type QueryCoursesIdByNameLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewQueryCoursesIdByNameLogic(ctx context.Context, svcCtx *svc.ServiceContext) *QueryCoursesIdByNameLogic {
	return &QueryCoursesIdByNameLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *QueryCoursesIdByNameLogic) QueryCoursesIdByName(keyword string) (resp []int64, err error) {
	if keyword == "" {
		return []int64{}, nil
	}
	ids, err := l.svcCtx.CourseQueryModel.QueryIdsByName(l.ctx, keyword)
	if err != nil {
		return nil, err
	}
	if ids == nil {
		ids = []int64{}
	}
	return ids, nil
}
