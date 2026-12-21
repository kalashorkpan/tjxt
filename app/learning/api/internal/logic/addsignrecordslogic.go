// Code scaffolded by goctl. Safe to edit.
// goctl 1.11.0

package logic

import (
	"context"
	"time"

	"tianji/app/learning/api/internal/svc"
	"tianji/app/learning/api/internal/types"
	"tianji/app/learning/model"
	"tianji/pkg/authctx"
	"tianji/pkg/errcode"

	"github.com/zeromicro/go-zero/core/logx"
)

type AddSignRecordsLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewAddSignRecordsLogic(ctx context.Context, svcCtx *svc.ServiceContext) *AddSignRecordsLogic {
	return &AddSignRecordsLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

// AddSignRecords 每日签到（重复签到返回已有积分）。
func (l *AddSignRecordsLogic) AddSignRecords() (resp *types.SignResultVO, err error) {
	userId := authctx.UserID(l.ctx)
	begin := time.Now().Truncate(24 * time.Hour)

	// 今日已签到则直接返回
	cnt, err := l.svcCtx.PointsRecordModel.CountByUserAndTypeSince(l.ctx, userId, PointsTypeSign, begin)
	if err != nil {
		return nil, err
	}
	if cnt > 0 {
		return &types.SignResultVO{Points: PointsSignReward}, nil
	}

	// 写入签到积分记录
	r := &model.PointsRecord{
		UserId: userId,
		Type:   PointsTypeSign,
		Points: PointsSignReward,
	}
	if _, err := l.svcCtx.PointsRecordModel.Insert(l.ctx, r); err != nil {
		return nil, errcode.ErrDbSave
	}
	return &types.SignResultVO{Points: PointsSignReward}, nil
}
