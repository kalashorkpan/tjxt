// Code scaffolded by goctl. Safe to edit.
// goctl 1.11.0

package logic

import (
	"context"

	"tianji/app/message/api/internal/svc"
	"tianji/app/message/api/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type SendMessageLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewSendMessageLogic(ctx context.Context, svcCtx *svc.ServiceContext) *SendMessageLogic {
	return &SendMessageLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

// SendMessage 发送短信。
// 真实实现需调用第三方短信平台（阿里/腾讯云）发送接口；此处记录日志并返回成功。
func (l *SendMessageLogic) SendMessage(req *types.SmsInfoDTO) error {
	l.Infof("send sms to %s: %s", req.Phone, req.Content)
	return nil
}
