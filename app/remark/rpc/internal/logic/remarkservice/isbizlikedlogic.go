package remarkservicelogic

import (
	"context"

	"tianji/app/remark/rpc/internal/svc"
	"tianji/app/remark/rpc/remark"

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

// 批量查询点赞状态
func (l *IsBizLikedLogic) IsBizLiked(in *remark.IsBizLikedReq) (*remark.IsBizLikedResp, error) {
	// todo: add your logic here and delete this line

	return &remark.IsBizLikedResp{}, nil
}
