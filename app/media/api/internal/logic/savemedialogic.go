// Code scaffolded by goctl. Safe to edit.
// goctl 1.11.0

package logic

import (
	"context"

	"tianji/app/media/api/internal/svc"
	"tianji/app/media/api/internal/types"
	"tianji/app/media/model"
	"tianji/pkg/authctx"
	"tianji/pkg/errcode"
	"tianji/pkg/snowflake"

	"github.com/zeromicro/go-zero/core/logx"
)

type SaveMediaLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewSaveMediaLogic(ctx context.Context, svcCtx *svc.ServiceContext) *SaveMediaLogic {
	return &SaveMediaLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

// SaveMedia 保存媒体（上传成功后写入 media 记录）。
func (l *SaveMediaLogic) SaveMedia(req *types.MediaUploadResultDTO) (resp *types.MediaDTO, err error) {
	m := &model.Media{
		Id:       snowflake.Next(),
		FileId:   req.FileId,
		Filename: req.Name,
		MediaUrl: req.Url,
		Status:   MediaStatusUploaded,
		Creater:  authctx.UserID(l.ctx),
		Updater:  authctx.UserID(l.ctx),
		Deleted:  0,
	}
	if _, err := l.svcCtx.MediaModel.Insert(l.ctx, m); err != nil {
		return nil, errcode.ErrDbSave
	}
	return &types.MediaDTO{Id: m.Id, Name: m.Filename}, nil
}
