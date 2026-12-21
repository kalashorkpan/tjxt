// Code scaffolded by goctl. Safe to edit.
// goctl 1.11.0

package logic

import (
	"context"

	"tianji/app/message/api/internal/svc"
	"tianji/app/message/api/internal/types"
	"tianji/pkg/authctx"

	"github.com/zeromicro/go-zero/core/logx"
)

type QueryUserInBoxesPageLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewQueryUserInBoxesPageLogic(ctx context.Context, svcCtx *svc.ServiceContext) *QueryUserInBoxesPageLogic {
	return &QueryUserInBoxesPageLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *QueryUserInBoxesPageLogic) QueryUserInBoxesPage(req *types.UserInboxQuery) (resp *types.UserInboxPageDTO, err error) {
	userId := authctx.UserID(l.ctx)
	pageNo, pageSize := int64(req.PageNo), int64(req.PageSize)
	if pageNo < 1 {
		pageNo = 1
	}
	if pageSize < 1 {
		pageSize = 10
	}
	offset := (pageNo - 1) * pageSize

	// isRead 过滤：optional bool，未传时不过滤
	var isReadPtr *byte
	// 通过查询是否包含 isRead 参数判断（go-zero optional bool 默认 false，无法区分"未传"与"false"）
	// 此处简化：isRead=false 时不过滤，isRead=true 时仅查已读
	if req.IsRead {
		b := byte(1)
		isReadPtr = &b
	}
	// type 过滤：<0 表示不过滤（optional int 默认 0，无法区分未传；这里约定 type=0 也不过滤，因系统通知类型为 0）
	typ := int64(-1)
	if req.Type > 0 {
		typ = int64(req.Type)
	}

	total, err := l.svcCtx.UserInboxModel.CountByCondition(l.ctx, userId, isReadPtr, typ)
	if err != nil {
		return nil, err
	}
	list, err := l.svcCtx.UserInboxModel.FindByPage(l.ctx, userId, isReadPtr, typ, offset, pageSize)
	if err != nil {
		return nil, err
	}

	vos := make([]types.UserInboxDTO, 0, len(list))
	for _, m := range list {
		vos = append(vos, types.UserInboxDTO{
			Id:        m.Id,
			Type:      int(m.Type),
			Title:     m.Title,
			Content:   m.Content,
			IsRead:    m.IsRead == 1,
			Publisher: m.Publisher,
			PushTime:  m.PushTime.Format("2006-01-02 15:04:05"),
		})
	}
	return &types.UserInboxPageDTO{Total: total, Pages: pages(total, pageSize), List: vos}, nil
}
