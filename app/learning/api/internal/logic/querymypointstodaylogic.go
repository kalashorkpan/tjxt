// Code scaffolded by goctl. Safe to edit.
// goctl 1.11.0

package logic

import (
	"context"
	"time"

	"tianji/app/learning/api/internal/svc"
	"tianji/app/learning/api/internal/types"
	"tianji/pkg/authctx"

	"github.com/zeromicro/go-zero/core/logx"
)

type QueryMyPointsTodayLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewQueryMyPointsTodayLogic(ctx context.Context, svcCtx *svc.ServiceContext) *QueryMyPointsTodayLogic {
	return &QueryMyPointsTodayLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

// QueryMyPointsToday 查询今日积分明细（按类型汇总）。
func (l *QueryMyPointsTodayLogic) QueryMyPointsToday() (resp []types.PointsStatisticsVO, err error) {
	userId := authctx.UserID(l.ctx)
	begin := time.Now().Truncate(24 * time.Hour)
	records, err := l.svcCtx.PointsRecordModel.ListByUserAndTypeSince(l.ctx, userId, begin)
	if err != nil {
		return nil, err
	}

	// 按类型汇总
	typeMap := make(map[int64]int64)
	for _, r := range records {
		typeMap[r.Type] += r.Points
	}

	typeNames := map[int64]string{
		PointsTypeLearn:   "学习",
		PointsTypeSign:    "签到",
		PointsTypeQA:      "问答",
		PointsTypeNote:    "笔记",
		PointsTypeComment: "评价",
	}
	vos := make([]types.PointsStatisticsVO, 0, len(typeMap))
	for typ, pts := range typeMap {
		name, ok := typeNames[typ]
		if !ok {
			name = "其它"
		}
		vos = append(vos, types.PointsStatisticsVO{Type: name, Points: int(pts)})
	}
	return vos, nil
}
