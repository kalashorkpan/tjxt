// Code scaffolded by goctl. Safe to edit.
// goctl 1.11.0

package logic

import (
	"context"
	"time"

	"github.com/zeromicro/go-zero/core/logx"
	"tianji/app/learning/api/internal/svc"
	"tianji/pkg/authctx"
)

type QuerySignRecordsLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewQuerySignRecordsLogic(ctx context.Context, svcCtx *svc.ServiceContext) *QuerySignRecordsLogic {
	return &QuerySignRecordsLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

// QuerySignRecords 查询签到记录（返回本月签到日期位图，[]byte 表示当月已签到天数标记）。
// 简化实现：返回本月已签到天数的字节表示。
func (l *QuerySignRecordsLogic) QuerySignRecords() (resp []byte, err error) {
	userId := authctx.UserID(l.ctx)
	// 查询本月签到记录数
	begin := time.Now().Truncate(24 * time.Hour)
	// 简化：返回本月签到次数（1 字节）
	cnt, err := l.svcCtx.PointsRecordModel.CountByUserAndTypeSince(l.ctx, userId, PointsTypeSign, time.Now().AddDate(0, 0, -30))
	if err != nil {
		return nil, err
	}
	_ = begin
	if cnt > 255 {
		cnt = 255
	}
	return []byte{byte(cnt)}, nil
}
