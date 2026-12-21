// Code scaffolded by goctl. Safe to edit.
// goctl 1.11.0

package logic

import (
	"context"

	"tianji/app/course/api/internal/svc"
	"tianji/app/course/api/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type MediaUserInfoLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewMediaUserInfoLogic(ctx context.Context, svcCtx *svc.ServiceContext) *MediaUserInfoLogic {
	return &MediaUserInfoLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *MediaUserInfoLogic) MediaUserInfo(mediaIds []int64) (resp []types.MediaQuoteDTO, err error) {
	if len(mediaIds) == 0 {
		return []types.MediaQuoteDTO{}, nil
	}
	counts, err := l.svcCtx.CourseCatalogueModel.CountByMediaIds(l.ctx, mediaIds)
	if err != nil {
		return nil, err
	}
	resp = make([]types.MediaQuoteDTO, 0, len(mediaIds))
	for _, id := range mediaIds {
		resp = append(resp, types.MediaQuoteDTO{MediaId: id, QuoteNum: int(counts[id])})
	}
	return resp, nil
}
