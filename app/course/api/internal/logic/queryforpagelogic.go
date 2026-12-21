// Code scaffolded by goctl. Safe to edit.
// goctl 1.11.0

package logic

import (
	"context"

	"tianji/app/course/api/internal/svc"
	"tianji/app/course/api/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type QueryForPageLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewQueryForPageLogic(ctx context.Context, svcCtx *svc.ServiceContext) *QueryForPageLogic {
	return &QueryForPageLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *QueryForPageLogic) QueryForPage(req *types.CoursePageQuery) (resp *types.CoursePageDTO, err error) {
	list, err := l.svcCtx.CourseModel.FindByPage(l.ctx, req.PageNo, req.PageSize, req.Name, req.Category, req.Status)
	if err != nil {
		return nil, err
	}
	total, err := l.svcCtx.CourseModel.CountByCondition(l.ctx, req.Name, req.Category, req.Status)
	if err != nil {
		return nil, err
	}
	voList := make([]types.CoursePageVO, 0, len(list))
	for _, c := range list {
		voList = append(voList, courseToPageVO(c))
	}
	return &types.CoursePageDTO{
		Total: total,
		Pages: pages(total, int64(req.PageSize)),
		List:  voList,
	}, nil
}
