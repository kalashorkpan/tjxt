// Code scaffolded by goctl. Safe to edit.
// goctl 1.11.0

package logic

import (
	"context"
	"database/sql"
	"time"

	"tianji/app/message/api/internal/svc"
	"tianji/app/message/api/internal/types"
	"tianji/app/message/model"
	"tianji/pkg/authctx"
	"tianji/pkg/errcode"
	"tianji/pkg/snowflake"

	"github.com/zeromicro/go-zero/core/logx"
)

type SaveNoticeTaskLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewSaveNoticeTaskLogic(ctx context.Context, svcCtx *svc.ServiceContext) *SaveNoticeTaskLogic {
	return &SaveNoticeTaskLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *SaveNoticeTaskLogic) SaveNoticeTask(req *types.NoticeTaskFormDTO) (resp int64, err error) {
	id := req.Id
	if id == 0 {
		id = snowflake.Next()
	}
	// 解析预期执行时间（可选）
	var pushTime = sql.NullTime{}
	if req.SendTime != "" {
		if t, perr := time.Parse("2006-01-02 15:04:05", req.SendTime); perr == nil {
			pushTime = sqlNullTime(t)
		}
	}
	m := &model.NoticeTask{
		Id:         id,
		TemplateId: req.TemplateId,
		Name:       "",
		Partial:    byteOf(req.TargetUserType > 0),
		PushTime:   pushTime,
		MaxTimes:   1,
		Finished:   NoticeTaskUnfinished,
		Creater:    authctx.UserID(l.ctx),
		Updater:    authctx.UserID(l.ctx),
	}
	if _, err := l.svcCtx.NoticeTaskModel.Insert(l.ctx, m); err != nil {
		return 0, errcode.ErrDbSave
	}
	return id, nil
}
