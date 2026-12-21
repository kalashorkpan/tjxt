package remarkservicelogic

import (
	"context"

	"tianji/app/remark/rpc/internal/svc"
	"tianji/app/remark/rpc/remark"
	"tianji/pkg/authctx"

	"github.com/zeromicro/go-zero/core/logx"
)

type IsBizLikedLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewIsBizLikedLogic(ctx context.Context, svcCtx *svc.ServiceContext) *IsBizLikedLogic {
	return &IsBizLikedLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

// 批量查询点赞状态（对齐 Java LikedRecordRedisServiceImpl.isBizLiked）。
// 返回当前用户已点赞的 bizId 集合。用户 id 从鉴权上下文获取。
func (l *IsBizLikedLogic) IsBizLiked(in *remark.IsBizLikedReq) (*remark.IsBizLikedResp, error) {
	userId := authctx.UserID(l.ctx)
	if userId == 0 {
		return &remark.IsBizLikedResp{LikedBizIds: []int64{}}, nil
	}
	liked, err := l.svcCtx.LikedRecordModel.IsBizLikedAny(l.ctx, userId, in.GetBizIds())
	if err != nil {
		return nil, err
	}
	return &remark.IsBizLikedResp{LikedBizIds: liked}, nil
}
