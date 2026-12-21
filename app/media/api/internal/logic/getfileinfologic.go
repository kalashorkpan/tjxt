// Code scaffolded by goctl. Safe to edit.
// goctl 1.11.0

package logic

import (
	"context"

	"tianji/app/media/api/internal/svc"
	"tianji/app/media/api/internal/types"
	"tianji/app/media/model"
	"tianji/pkg/errcode"

	"github.com/zeromicro/go-zero/core/logx"
)

type GetFileInfoLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewGetFileInfoLogic(ctx context.Context, svcCtx *svc.ServiceContext) *GetFileInfoLogic {
	return &GetFileInfoLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *GetFileInfoLogic) GetFileInfo(id int64) (resp *types.FileDTO, err error) {
	f, err := l.svcCtx.FileModel.FindOne(l.ctx, id)
	if err != nil {
		if err == model.ErrNotFound {
			return nil, errcode.New("文件不存在")
		}
		return nil, err
	}
	return &types.FileDTO{Id: f.Id, Url: f.Key, Name: f.Filename}, nil
}
