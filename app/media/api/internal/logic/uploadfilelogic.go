// Code scaffolded by goctl. Safe to edit.
// goctl 1.11.0

package logic

import (
	"context"
	"net/http"

	"tianji/app/media/api/internal/svc"
	"tianji/app/media/api/internal/types"
	"tianji/app/media/model"
	"tianji/pkg/errcode"
	"tianji/pkg/snowflake"

	"github.com/zeromicro/go-zero/core/logx"
)

type UploadFileLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewUploadFileLogic(ctx context.Context, svcCtx *svc.ServiceContext) *UploadFileLogic {
	return &UploadFileLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

// UploadFile 上传文件（解析 multipart 文件流，写入 file 记录）。
// 真实实现还需将文件流上传到云端对象存储并回填 key/url；此处仅持久化文件元数据。
func (l *UploadFileLogic) UploadFile(r *http.Request) (resp *types.FileDTO, err error) {
	// 解析 multipart 表单，限制内存 32MB
	if err := r.ParseMultipartForm(32 << 20); err != nil {
		return nil, errcode.ErrParamIllegal
	}
	file, header, err := r.FormFile("file")
	if err != nil {
		return nil, errcode.ErrParamIllegal
	}
	defer file.Close()

	f := &model.File{
		Id:       snowflake.Next(),
		Key:      header.Filename,
		Filename: header.Filename,
		Status:   FileStatusUpload,
		Platform: 1, // 腾讯
		Creater:  0,
		Updater:  0,
		Deleted:  0,
	}
	if _, err := l.svcCtx.FileModel.Insert(l.ctx, f); err != nil {
		return nil, errcode.ErrDbSave
	}
	return &types.FileDTO{Id: f.Id, Url: "", Name: f.Filename}, nil
}
