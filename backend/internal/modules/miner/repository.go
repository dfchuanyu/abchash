package miner

import (
	"context"
	"fmt"

	"cloud-platform/backend/internal/shared/db"
	"xorm.io/xorm"
)

// Repository handles miner data access
type Repository struct{}

// NewRepository creates a new miner repository
func NewRepository() *Repository {
	return &Repository{}
}

// ===== 通用查询参数 =====

// ListQuery 通用分页查询
type ListQuery struct {
	Page      int    `form:"page,default=1"`
	PageSize  int    `form:"page_size,default=20"`
	Status    string `form:"status"`
	Currency  string `form:"currency"`
	Algorithm string `form:"algorithm"`
	Keyword   string `form:"keyword"`
	ShowAll   bool   `form:"-"` // 管理端使用：true 时不过滤下架商品
}

func (q *ListQuery) normalize() {
	if q.Page <= 0 {
		q.Page = 1
	}
	if q.PageSize <= 0 {
		q.PageSize = 20
	}
}

// ===== Miner（基础矿机）CRUD =====

func (r *Repository) CreateMiner(ctx context.Context, m *Miner) error {
	_, err := db.Engine().Insert(m)
	return err
}

func (r *Repository) FindMinerByID(ctx context.Context, id int64) (*Miner, error) {
	m := &Miner{}
	has, err := db.Engine().ID(id).Get(m)
	if err != nil {
		return nil, err
	}
	if !has {
		return nil, nil
	}
	return m, nil
}

func (r *Repository) FindMinerBySlug(ctx context.Context, slug string) (*Miner, error) {
	m := &Miner{}
	has, err := db.Engine().Where("slug = ?", slug).Get(m)
	if err != nil {
		return nil, err
	}
	if !has {
		return nil, nil
	}
	return m, nil
}

func (r *Repository) UpdateMiner(ctx context.Context, m *Miner) error {
	_, err := db.Engine().ID(m.ID).AllCols().Update(m)
	return err
}

func (r *Repository) DeleteMiner(ctx context.Context, id int64) error {
	_, err := db.Engine().ID(id).Delete(&Miner{})
	return err
}

func (r *Repository) ListMiners(ctx context.Context, query ListQuery) ([]*Miner, int64, error) {
	query.normalize()
	miners := make([]*Miner, 0)
	session := db.Engine().NewSession()
	defer session.Close()

	if query.Currency != "" {
		session = session.Where("currency LIKE ?", fmt.Sprintf("%%%s%%", query.Currency))
	}
	if query.Algorithm != "" {
		session = session.Where("algorithm = ?", query.Algorithm)
	}
	if query.Keyword != "" {
		session = session.Where("name LIKE ?", fmt.Sprintf("%%%s%%", query.Keyword))
	}

	total, err := session.
		OrderBy("sort_order DESC, created_at DESC").
		Limit(query.PageSize, (query.Page-1)*query.PageSize).
		FindAndCount(&miners)
	if err != nil {
		return nil, 0, err
	}
	return miners, total, nil
}

// ===== HostedMiner（在架矿机）CRUD =====

func (r *Repository) CreateHosted(ctx context.Context, h *HostedMiner) error {
	_, err := db.Engine().Insert(h)
	return err
}

func (r *Repository) FindHostedByID(ctx context.Context, id int64) (*HostedMiner, error) {
	h := &HostedMiner{}
	has, err := db.Engine().ID(id).Get(h)
	if err != nil {
		return nil, err
	}
	if !has {
		return nil, nil
	}
	return h, nil
}

func (r *Repository) FindHostedBySlug(ctx context.Context, slug string) (*HostedMiner, error) {
	h := &HostedMiner{}
	has, err := db.Engine().Where("slug = ?", slug).Get(h)
	if err != nil {
		return nil, err
	}
	if !has {
		return nil, nil
	}
	return h, nil
}

var hostedMinerUpdateCols = []string{
	"miner_id", "slug", "badge", "status",
	"price", "price_unit", "unit_price", "deposit", "other_fee",
	"hosting_fee", "hosting_daily", "hosting_fee_unit",
	"batch_total", "available_qty", "sold_percentage", "total_sold",
	"pool", "effective_date", "list_date", "estimated_delivery",
	"location", "sale_status", "payment_method",
	"tax_rate", "tax_desc", "deposit_hint",
	"warranty_period", "has_after_sale", "payback_period", "opex_ratio",
	"contract_days",
	"fee_description", "faq", "disclaimer",
	"featured", "featured_sort", "sort_order",
	"updated_at",
}

func (r *Repository) UpdateHosted(ctx context.Context, h *HostedMiner) error {
	_, err := db.Engine().ID(h.ID).Cols(hostedMinerUpdateCols...).Update(h)
	return err
}

func (r *Repository) DeleteHosted(ctx context.Context, id int64) error {
	_, err := db.Engine().ID(id).Delete(&HostedMiner{})
	return err
}

func (r *Repository) ListHosted(ctx context.Context, query ListQuery) ([]*HostedMiner, int64, error) {
	query.normalize()
	items := make([]*HostedMiner, 0)
	session := db.Engine().NewSession()
	defer session.Close()

	if query.Status != "" {
		session = session.Where("status = ?", query.Status)
	} else if !query.ShowAll {
		// 前台默认过滤下架商品，后台管理端（ShowAll=true）显示全部
		session = session.Where("status != ?", MinerStatusOffline)
	}
	if query.Keyword != "" {
		session = session.Where("slug LIKE ?", fmt.Sprintf("%%%s%%", query.Keyword))
	}

	total, err := session.
		OrderBy("sort_order DESC, created_at DESC").
		Limit(query.PageSize, (query.Page-1)*query.PageSize).
		FindAndCount(&items)
	if err != nil {
		return nil, 0, err
	}
	return items, total, nil
}

// ListFeaturedHosted 查询首页推荐的在架矿机
func (r *Repository) ListFeaturedHosted(ctx context.Context, limit int) ([]*HostedMiner, error) {
	if limit <= 0 {
		limit = 3
	}
	items := make([]*HostedMiner, 0)
	err := db.Engine().
		Where("featured = ? AND status = ?", true, MinerStatusActive).
		OrderBy("featured_sort ASC, id DESC").
		Limit(limit).
		Find(&items)
	if err != nil {
		return nil, err
	}
	return items, nil
}

func (r *Repository) DeleteHostedByMinerID(ctx context.Context, minerID int64) error {
	_, err := db.Engine().Where("miner_id = ?", minerID).Delete(&HostedMiner{})
	return err
}

// ===== DirectMiner（矿机直购）CRUD =====

func (r *Repository) CreateDirect(ctx context.Context, d *DirectMiner) error {
	_, err := db.Engine().Insert(d)
	return err
}

func (r *Repository) FindDirectByID(ctx context.Context, id int64) (*DirectMiner, error) {
	d := &DirectMiner{}
	has, err := db.Engine().ID(id).Get(d)
	if err != nil {
		return nil, err
	}
	if !has {
		return nil, nil
	}
	return d, nil
}

func (r *Repository) FindDirectBySlug(ctx context.Context, slug string) (*DirectMiner, error) {
	d := &DirectMiner{}
	has, err := db.Engine().Where("slug = ?", slug).Get(d)
	if err != nil {
		return nil, err
	}
	if !has {
		return nil, nil
	}
	return d, nil
}

func (r *Repository) UpdateDirect(ctx context.Context, d *DirectMiner) error {
	_, err := db.Engine().ID(d.ID).AllCols().Update(d)
	return err
}

func (r *Repository) DeleteDirect(ctx context.Context, id int64) error {
	_, err := db.Engine().ID(id).Delete(&DirectMiner{})
	return err
}

func (r *Repository) ListDirect(ctx context.Context, query ListQuery) ([]*DirectMiner, int64, error) {
	query.normalize()
	items := make([]*DirectMiner, 0)
	session := db.Engine().NewSession()
	defer session.Close()

	if query.Status != "" {
		session = session.Where("status = ?", query.Status)
	} else if !query.ShowAll {
		// 前台默认过滤下架商品，后台管理端（ShowAll=true）显示全部
		session = session.Where("status != ?", MinerStatusOffline)
	}
	if query.Keyword != "" {
		session = session.Where("slug LIKE ?", fmt.Sprintf("%%%s%%", query.Keyword))
	}

	total, err := session.
		OrderBy("sort_order DESC, created_at DESC").
		Limit(query.PageSize, (query.Page-1)*query.PageSize).
		FindAndCount(&items)
	if err != nil {
		return nil, 0, err
	}
	return items, total, nil
}

func (r *Repository) DeleteDirectByMinerID(ctx context.Context, minerID int64) error {
	_, err := db.Engine().Where("miner_id = ?", minerID).Delete(&DirectMiner{})
	return err
}

// ===== 包级便捷函数（供其他模块调用） =====

func GetMinerByID(id int64) (*Miner, error) {
	m := &Miner{}
	has, err := db.Engine().ID(id).Get(m)
	if err != nil {
		return nil, err
	}
	if !has {
		return nil, nil
	}
	return m, nil
}

func GetHostedMinerByID(id int64) (*HostedMiner, error) {
	h := &HostedMiner{}
	has, err := db.Engine().ID(id).Get(h)
	if err != nil {
		return nil, err
	}
	if !has {
		return nil, nil
	}
	return h, nil
}

func GetDirectMinerByID(id int64) (*DirectMiner, error) {
	d := &DirectMiner{}
	has, err := db.Engine().ID(id).Get(d)
	if err != nil {
		return nil, err
	}
	if !has {
		return nil, nil
	}
	return d, nil
}

// ===== 库存操作函数（供 order 模块调用） =====

// DeductHostedStock 扣减在架矿机库存（事务内使用行锁）
// 返回 error 如果库存不足
func DeductHostedStock(session *xorm.Session, id int64, qty int) error {
	h := &HostedMiner{}
	has, err := session.ForUpdate().ID(id).Get(h)
	if err != nil {
		return fmt.Errorf("查询在架矿机失败: %w", err)
	}
	if !has {
		return fmt.Errorf("在架矿机不存在: %d", id)
	}
	if h.AvailableQty < qty {
		return fmt.Errorf("库存不足: %s 剩余%d台, 需要%d台", h.Slug, h.AvailableQty, qty)
	}

	h.AvailableQty -= qty
	// 更新销售百分比
	if h.BatchTotal > 0 {
		sold := h.BatchTotal - h.AvailableQty
		h.SoldPercentage = fmt.Sprintf("%.0f%%", float64(sold)/float64(h.BatchTotal)*100)
	}
	// 库存归零时自动更新状态
	if h.AvailableQty == 0 {
		h.Status = string(MinerStatusSoldOut)
		h.SaleStatus = "已售罄"
		h.Badge = "SOLD OUT"
	}

	_, err = session.ID(id).Cols("available_qty", "sold_percentage", "status", "sale_status", "badge", "updated_at").Update(h)
	return err
}

// RestoreHostedStock 恢复在架矿机库存（取消订单时调用）
func RestoreHostedStock(session *xorm.Session, id int64, qty int) error {
	h := &HostedMiner{}
	has, err := session.ForUpdate().ID(id).Get(h)
	if err != nil {
		return fmt.Errorf("查询在架矿机失败: %w", err)
	}
	if !has {
		return fmt.Errorf("在架矿机不存在: %d", id)
	}

	h.AvailableQty += qty
	// 确保不超过批次总量
	if h.AvailableQty > h.BatchTotal {
		h.AvailableQty = h.BatchTotal
	}
	// 更新销售百分比
	if h.BatchTotal > 0 {
		sold := h.BatchTotal - h.AvailableQty
		h.SoldPercentage = fmt.Sprintf("%.0f%%", float64(sold)/float64(h.BatchTotal)*100)
	}
	// 库存恢复后，如果状态是售罄则改为在售
	if h.Status == string(MinerStatusSoldOut) && h.AvailableQty > 0 {
		h.Status = string(MinerStatusActive)
		h.SaleStatus = "在售"
		h.Badge = "HOT"
	}

	_, err = session.ID(id).Cols("available_qty", "sold_percentage", "status", "sale_status", "badge", "updated_at").Update(h)
	return err
}

// DeductDirectStock 扣减直购矿机库存
func DeductDirectStock(session *xorm.Session, id int64, qty int) error {
	d := &DirectMiner{}
	has, err := session.ForUpdate().ID(id).Get(d)
	if err != nil {
		return fmt.Errorf("查询直购矿机失败: %w", err)
	}
	if !has {
		return fmt.Errorf("直购矿机不存在: %d", id)
	}
	if d.AvailableQty < qty {
		return fmt.Errorf("库存不足: %s 剩余%d台, 需要%d台", d.Slug, d.AvailableQty, qty)
	}

	d.AvailableQty -= qty
	if d.AvailableQty == 0 {
		d.Status = string(MinerStatusSoldOut)
		d.Badge = "SOLD OUT"
	}

	_, err = session.ID(id).Cols("available_qty", "status", "badge", "updated_at").Update(d)
	return err
}

// RestoreDirectStock 恢复直购矿机库存
func RestoreDirectStock(session *xorm.Session, id int64, qty int) error {
	d := &DirectMiner{}
	has, err := session.ForUpdate().ID(id).Get(d)
	if err != nil {
		return fmt.Errorf("查询直购矿机失败: %w", err)
	}
	if !has {
		return fmt.Errorf("直购矿机不存在: %d", id)
	}

	d.AvailableQty += qty
	if d.AvailableQty > d.BatchTotal {
		d.AvailableQty = d.BatchTotal
	}
	if d.Status == string(MinerStatusSoldOut) && d.AvailableQty > 0 {
		d.Status = string(MinerStatusActive)
		d.Badge = "HOT"
	}

	_, err = session.ID(id).Cols("available_qty", "status", "badge", "updated_at").Update(d)
	return err
}

// CheckHostedStock 检查在架矿机库存是否充足（非事务，仅读取校验）
func CheckHostedStock(id int64, qty int) error {
	h, err := GetHostedMinerByID(id)
	if err != nil {
		return fmt.Errorf("查询矿机失败: %w", err)
	}
	if h == nil {
		return fmt.Errorf("矿机不存在")
	}
	if h.Status == string(MinerStatusSoldOut) || h.Status == string(MinerStatusOffline) {
		return fmt.Errorf("商品已下架或售罄")
	}
	if h.AvailableQty < qty {
		return fmt.Errorf("库存不足，剩余%d台", h.AvailableQty)
	}
	return nil
}

// CheckDirectStock 检查直购矿机库存是否充足
func CheckDirectStock(id int64, qty int) error {
	d, err := GetDirectMinerByID(id)
	if err != nil {
		return fmt.Errorf("查询矿机失败: %w", err)
	}
	if d == nil {
		return fmt.Errorf("矿机不存在")
	}
	if d.Status == string(MinerStatusSoldOut) || d.Status == string(MinerStatusOffline) {
		return fmt.Errorf("商品已下架或售罄")
	}
	if d.AvailableQty < qty {
		return fmt.Errorf("库存不足，剩余%d台", d.AvailableQty)
	}
	return nil
}
