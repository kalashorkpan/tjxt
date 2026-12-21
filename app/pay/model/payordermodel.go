package model

import (
	"context"
	"fmt"
	"time"

	"github.com/zeromicro/go-zero/core/stores/cache"
	"github.com/zeromicro/go-zero/core/stores/sqlx"
)

var _ PayOrderModel = (*customPayOrderModel)(nil)

type (
	// PayOrderModel is an interface to be customized, add more methods here,
	// and implement the added methods in customPayOrderModel.
	PayOrderModel interface {
		payOrderModel
		// UpdateQrCode 更新支付二维码链接 + 状态为待支付
		UpdateQrCode(ctx context.Context, id int64, qrCodeUrl string) error
		// MarkPaySuccess 标记支付成功（乐观锁：仅待提交/待支付状态可更新）
		MarkPaySuccess(ctx context.Context, id int64, successTime time.Time) (bool, error)
		// CloseOrder 关闭支付单
		CloseOrder(ctx context.Context, id int64) error
	}

	customPayOrderModel struct {
		*defaultPayOrderModel
	}
)

// NewPayOrderModel returns a model for the database table.
func NewPayOrderModel(conn sqlx.SqlConn, c cache.CacheConf, opts ...cache.Option) PayOrderModel {
	return &customPayOrderModel{
		defaultPayOrderModel: newPayOrderModel(conn, c, opts...),
	}
}

// UpdateQrCode 更新支付二维码链接 + 状态为待支付。
func (m *customPayOrderModel) UpdateQrCode(ctx context.Context, id int64, qrCodeUrl string) error {
	query := fmt.Sprintf("update %s set `qr_code_url` = ?, `status` = 1 where `id` = ?", m.table)
	_, err := m.ExecNoCacheCtx(ctx, query, qrCodeUrl, id)
	return err
}

// MarkPaySuccess 标记支付成功（乐观锁，幂等）。
func (m *customPayOrderModel) MarkPaySuccess(ctx context.Context, id int64, successTime time.Time) (bool, error) {
	query := fmt.Sprintf("update %s set `status` = 3, `notify_status` = 1, `pay_success_time` = ? where `id` = ? and `status` in (0, 1)", m.table)
	res, err := m.ExecNoCacheCtx(ctx, query, successTime, id)
	if err != nil {
		return false, err
	}
	affected, err := res.RowsAffected()
	if err != nil {
		return false, err
	}
	return affected > 0, nil
}

// CloseOrder 关闭支付单。
func (m *customPayOrderModel) CloseOrder(ctx context.Context, id int64) error {
	query := fmt.Sprintf("update %s set `status` = 2 where `id` = ?", m.table)
	_, err := m.ExecNoCacheCtx(ctx, query, id)
	return err
}
