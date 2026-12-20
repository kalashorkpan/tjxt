// Code scaffolded by goctl. Safe to edit.
// goctl 1.11.0

package logic

import (
	"context"

	"github.com/zeromicro/go-zero/core/logx"
	"tianji/app/learning/api/internal/svc"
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

func (l *QuerySignRecordsLogic) QuerySignRecords() (resp []byte, err error) {
	// todo: add your logic here and delete this line

	return
}
