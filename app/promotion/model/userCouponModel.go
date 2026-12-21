package model

import (
	"context"
	"fmt"

	"github.com/zeromicro/go-zero/core/stores/cache"
	"github.com/zeromicro/go-zero/core/stores/sqlx"
)

var _ UserCouponModel = (*customUserCouponModel)(nil)

type (
	// UserCouponModel is an interface to be customized, add more methods here,
	// and implement the added methods in customUserCouponModel.
	UserCouponModel interface {
		userCouponModel
		// FindByIds 批量查询用户券
		FindByIds(ctx context.Context, ids []int64) ([]*UserCoupon, error)
		// UpdateStatusByIds 批量更新状态（核销/退还）
		UpdateStatusByIds(ctx context.Context, ids []int64, status int64) error
		// QueryMyCoupons 查询用户所有可用优惠券（join coupon，返回券模板 + 用户券id）
		QueryMyCoupons(ctx context.Context, userId int64) ([]*UserCouponView, error)
		// QueryCouponByUserCouponIds 按用户券id查询优惠券（join coupon，含状态过滤）
		QueryCouponByUserCouponIds(ctx context.Context, userCouponIds []int64, status int64) ([]*UserCouponView, error)
		// FindByUserPage 按用户分页查询用户券（status<=0 表示不过滤），按 id 倒序
		FindByUserPage(ctx context.Context, userId, status int64, offset, limit int64) ([]*UserCoupon, error)
		// CountByUser 按用户统计用户券数（status<=0 表示不过滤）
		CountByUser(ctx context.Context, userId, status int64) (int64, error)
		// FindByUserAndCouponId 查询用户是否已领取某优惠券
		FindByUserAndCouponId(ctx context.Context, userId, couponId int64) ([]*UserCoupon, error)
	}

	customUserCouponModel struct {
		*defaultUserCouponModel
	}
)

// UserCouponView 用户券 + 优惠券模板（join 查询结果）。
// 用于优惠方案计算，包含券模板规则字段和用户券 id。
type UserCouponView struct {
	UserCouponId      int64 `db:"user_coupon_id"`      // 用户券id
	CouponId          int64 `db:"id"`                  // 优惠券模板id
	DiscountType      int64 `db:"discount_type"`       // 折扣类型
	Specific          bool  `db:"specific"`            // 是否限定作用范围
	DiscountValue     int64 `db:"discount_value"`      // 折扣值
	ThresholdAmount   int64 `db:"threshold_amount"`    // 使用门槛
	MaxDiscountAmount int64 `db:"max_discount_amount"` // 最高优惠金额
}

// NewUserCouponModel returns a model for the database table.
func NewUserCouponModel(conn sqlx.SqlConn, c cache.CacheConf, opts ...cache.Option) UserCouponModel {
	return &customUserCouponModel{
		defaultUserCouponModel: newUserCouponModel(conn, c, opts...),
	}
}

// FindByIds 批量查询用户券。
func (m *customUserCouponModel) FindByIds(ctx context.Context, ids []int64) ([]*UserCoupon, error) {
	if len(ids) == 0 {
		return nil, nil
	}
	query := fmt.Sprintf("select %s from %s where `id` in (%s)", userCouponRows, m.table, placeholders(len(ids)))
	args := make([]interface{}, 0, len(ids))
	for _, id := range ids {
		args = append(args, id)
	}
	var resp []*UserCoupon
	err := m.QueryRowsNoCacheCtx(ctx, &resp, query, args...)
	if err != nil {
		return nil, err
	}
	return resp, nil
}

// UpdateStatusByIds 批量更新状态（核销/退还）。
func (m *customUserCouponModel) UpdateStatusByIds(ctx context.Context, ids []int64, status int64) error {
	if len(ids) == 0 {
		return nil
	}
	query := fmt.Sprintf("update %s set `status` = ? where `id` in (%s)", m.table, placeholders(len(ids)))
	args := make([]interface{}, 0, len(ids)+1)
	args = append(args, status)
	for _, id := range ids {
		args = append(args, id)
	}
	_, err := m.ExecNoCacheCtx(ctx, query, args...)
	return err
}

// placeholders 生成 n 个逗号分隔的 "?" 占位符。
func placeholders(n int) string {
	b := make([]byte, 0, n*2-1)
	for i := 0; i < n; i++ {
		if i > 0 {
			b = append(b, ',')
		}
		b = append(b, '?')
	}
	return string(b)
}

// QueryMyCoupons 查询用户所有可用优惠券（join coupon，status=1 未使用）。
func (m *customUserCouponModel) QueryMyCoupons(ctx context.Context, userId int64) ([]*UserCouponView, error) {
	query := `select uc.id as user_coupon_id, c.id, c.discount_type, c.` + "`specific`" + `, c.discount_value, c.threshold_amount, c.max_discount_amount
		from ` + m.table + ` uc inner join ` + "`coupon`" + ` c on uc.coupon_id = c.id
		where uc.user_id = ? and uc.status = 1`
	var resp []*UserCouponView
	err := m.QueryRowsNoCacheCtx(ctx, &resp, query, userId)
	if err != nil {
		return nil, err
	}
	return resp, nil
}

// QueryCouponByUserCouponIds 按用户券id查询优惠券（join coupon，含状态过滤）。
func (m *customUserCouponModel) QueryCouponByUserCouponIds(ctx context.Context, userCouponIds []int64, status int64) ([]*UserCouponView, error) {
	if len(userCouponIds) == 0 {
		return nil, nil
	}
	query := fmt.Sprintf(`select uc.id as user_coupon_id, c.id, c.discount_type, c.`+"`specific`"+`, c.discount_value, c.threshold_amount, c.max_discount_amount
		from %s uc inner join `+"`coupon`"+` c on uc.coupon_id = c.id
		where uc.id in (%s) and uc.status = ?`, m.table, placeholders(len(userCouponIds)))
	args := make([]interface{}, 0, len(userCouponIds)+1)
	for _, id := range userCouponIds {
		args = append(args, id)
	}
	args = append(args, status)
	var resp []*UserCouponView
	err := m.QueryRowsNoCacheCtx(ctx, &resp, query, args...)
	if err != nil {
		return nil, err
	}
	return resp, nil
}

// FindByUserPage 按用户分页查询用户券（status<=0 表示不过滤），按 id 倒序。
func (m *customUserCouponModel) FindByUserPage(ctx context.Context, userId, status int64, offset, limit int64) ([]*UserCoupon, error) {
	var query string
	var args []interface{}
	if status > 0 {
		query = fmt.Sprintf("select %s from %s where `user_id` = ? and `status` = ? and `deleted` = 0 order by `id` desc limit ?, ?", userCouponRows, m.table)
		args = []interface{}{userId, status, offset, limit}
	} else {
		query = fmt.Sprintf("select %s from %s where `user_id` = ? and `deleted` = 0 order by `id` desc limit ?, ?", userCouponRows, m.table)
		args = []interface{}{userId, offset, limit}
	}
	var resp []*UserCoupon
	err := m.QueryRowsNoCacheCtx(ctx, &resp, query, args...)
	if err != nil {
		return nil, err
	}
	return resp, nil
}

// CountByUser 按用户统计用户券数（status<=0 表示不过滤）。
func (m *customUserCouponModel) CountByUser(ctx context.Context, userId, status int64) (int64, error) {
	var query string
	var args []interface{}
	if status > 0 {
		query = fmt.Sprintf("select count(*) from %s where `user_id` = ? and `status` = ? and `deleted` = 0", m.table)
		args = []interface{}{userId, status}
	} else {
		query = fmt.Sprintf("select count(*) from %s where `user_id` = ? and `deleted` = 0", m.table)
		args = []interface{}{userId}
	}
	var count int64
	err := m.QueryRowNoCacheCtx(ctx, &count, query, args...)
	if err != nil {
		return 0, err
	}
	return count, nil
}

// FindByUserAndCouponId 查询用户是否已领取某优惠券。
func (m *customUserCouponModel) FindByUserAndCouponId(ctx context.Context, userId, couponId int64) ([]*UserCoupon, error) {
	query := fmt.Sprintf("select %s from %s where `user_id` = ? and `coupon_id` = ? and `deleted` = 0", userCouponRows, m.table)
	var resp []*UserCoupon
	err := m.QueryRowsNoCacheCtx(ctx, &resp, query, userId, couponId)
	if err != nil {
		return nil, err
	}
	return resp, nil
}
