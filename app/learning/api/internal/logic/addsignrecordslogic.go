// Code scaffolded by goctl. Safe to edit.
// goctl 1.11.0

package logic

import (
	"context"

	"tianji/app/learning/api/internal/svc"
	"tianji/app/learning/api/internal/types"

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

func (l *AddSignRecordsLogic) AddSignRecords() (resp *types.SignResultVO, err error) {
	// todo: add your logic here and delete this line

	return
}
