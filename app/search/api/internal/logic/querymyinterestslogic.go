// Code scaffolded by goctl. Safe to edit.
// goctl 1.11.0

package logic

import (
	"context"

	"tianji/app/search/api/internal/svc"
	"tianji/app/search/api/internal/types"
	"tianji/pkg/authctx"
	"tianji/pkg/errcode"

	"github.com/zeromicro/go-zero/core/logx"
)

type QueryMyInterestsLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewQueryMyInterestsLogic(ctx context.Context, svcCtx *svc.ServiceContext) *QueryMyInterestsLogic {
	return &QueryMyInterestsLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

// QueryMyInterests 查询我的兴趣爱好，对齐 Java InterestsServiceImpl.queryMyInterests。
func (l *QueryMyInterestsLogic) QueryMyInterests() (resp []types.CategoryBasicDTO, err error) {
	userId := authctx.UserID(l.ctx)
	if userId == 0 {
		return nil, errcode.ErrUnauthorized
	}

	// 1. 查询兴趣 id
	ids, err := queryMyInterestsIds(l.ctx, l.svcCtx.InterestsModel, userId)
	if err != nil {
		return nil, err
	}
	if len(ids) == 0 {
		return []types.CategoryBasicDTO{}, nil
	}

	// 2. 查询分类详情
	categories, err := l.svcCtx.CategoryQueryModel.QueryByIds(l.ctx, ids)
	if err != nil {
		return nil, err
	}

	result := make([]types.CategoryBasicDTO, 0, len(categories))
	for _, c := range categories {
		result = append(result, types.CategoryBasicDTO{Id: c.Id, Name: c.Name})
	}
	return result, nil
}
