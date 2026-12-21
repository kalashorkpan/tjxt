// Code scaffolded by goctl. Safe to edit.
// goctl 1.11.0

package logic

import (
	"context"

	"tianji/app/message/api/internal/svc"
	"tianji/app/message/api/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type QuerySmsThirdPlatformsLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewQuerySmsThirdPlatformsLogic(ctx context.Context, svcCtx *svc.ServiceContext) *QuerySmsThirdPlatformsLogic {
	return &QuerySmsThirdPlatformsLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *QuerySmsThirdPlatformsLogic) QuerySmsThirdPlatforms(req *types.PageQuery) (resp *types.SmsThirdPlatformPageDTO, err error) {
	pageNo, pageSize := int64(req.PageNo), int64(req.PageSize)
	if pageNo < 1 {
		pageNo = 1
	}
	if pageSize < 1 {
		pageSize = 10
	}
	offset := (pageNo - 1) * pageSize

	total, err := l.svcCtx.SmsThirdPlatformModel.Count(l.ctx)
	if err != nil {
		return nil, err
	}
	list, err := l.svcCtx.SmsThirdPlatformModel.FindByPage(l.ctx, offset, pageSize)
	if err != nil {
		return nil, err
	}

	vos := make([]types.SmsThirdPlatformDTO, 0, len(list))
	for _, p := range list {
		vos = append(vos, types.SmsThirdPlatformDTO{Id: p.Id, Name: p.Name})
	}
	return &types.SmsThirdPlatformPageDTO{Total: total, Pages: pages(total, pageSize), List: vos}, nil
}
