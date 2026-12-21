// Code scaffolded by goctl. Safe to edit.
// goctl 1.11.0

package logic

import (
	"context"
	"strconv"
	"strings"

	"tianji/app/search/api/internal/svc"
	"tianji/app/search/api/internal/types"
	"tianji/pkg/authctx"
	"tianji/pkg/errcode"

	"github.com/zeromicro/go-zero/core/logx"
)

type SaveMyInterestsLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewSaveMyInterestsLogic(ctx context.Context, svcCtx *svc.ServiceContext) *SaveMyInterestsLogic {
	return &SaveMyInterestsLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

// SaveMyInterests 新增兴趣爱好，对齐 Java InterestsServiceImpl.saveInterests。
// 空列表则删除；否则以逗号拼接后 saveOrUpdate。
func (l *SaveMyInterestsLogic) SaveMyInterests(req *types.InterestsReq) error {
	userId := authctx.UserID(l.ctx)
	if userId == 0 {
		return errcode.ErrUnauthorized
	}

	// 拼接兴趣 id
	var ids []string
	for _, id := range req.InterestedIds {
		ids = append(ids, strconv.FormatInt(id, 10))
	}
	interests := strings.Join(ids, ",")

	return l.svcCtx.InterestsModel.SaveOrUpdate(l.ctx, userId, interests)
}
