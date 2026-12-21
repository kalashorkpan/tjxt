// Code scaffolded by goctl. Safe to edit.
// goctl 1.11.0

package logic

import (
	"context"
	"strconv"

	"github.com/zeromicro/go-zero/core/logx"
	"tianji/app/trade/api/internal/svc"
	"tianji/app/trade/model"
	"tianji/pkg/errcode"
)

type CheckCourseOrderInfoLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewCheckCourseOrderInfoLogic(ctx context.Context, svcCtx *svc.ServiceContext) *CheckCourseOrderInfoLogic {
	return &CheckCourseOrderInfoLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

// CheckCourseOrderInfo 校验课程是否存在已支付/已报名的订单明细。
func (l *CheckCourseOrderInfoLogic) CheckCourseOrderInfo(courseIdStr string) (resp bool, err error) {
	courseId, err := strconv.ParseInt(courseIdStr, 10, 64)
	if err != nil {
		return false, errcode.ErrParamIllegal
	}
	detail, err := l.svcCtx.OrderDetailModel.FindByCourseId(l.ctx, courseId)
	if err != nil {
		if err == model.ErrNotFound {
			return false, nil
		}
		return false, err
	}
	return detail != nil, nil
}
