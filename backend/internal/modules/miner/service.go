package miner

import (
	"context"
	"errors"
	"fmt"

	"cloud-platform/backend/internal/farm"
)

// Service handles miner business logic
type Service struct {
	repo *Repository
}

// NewService creates a new miner service
func NewService() *Service {
	return &Service{repo: NewRepository()}
}

// ===== 矿机基础数据 =====

func (s *Service) ListMiners(ctx context.Context, query ListQuery) ([]*Miner, int64, error) {
	return s.repo.ListMiners(ctx, query)
}

func (s *Service) GetMiner(ctx context.Context, id int64) (*Miner, error) {
	m, err := s.repo.FindMinerByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if m == nil {
		return nil, errors.New("矿机不存在")
	}
	return m, nil
}

func (s *Service) GetMinerBySlug(ctx context.Context, slug string) (*Miner, error) {
	m, err := s.repo.FindMinerBySlug(ctx, slug)
	if err != nil {
		return nil, err
	}
	if m == nil {
		return nil, errors.New("矿机不存在")
	}
	return m, nil
}

func (s *Service) CreateMiner(ctx context.Context, m *Miner) error {
	existing, err := s.repo.FindMinerBySlug(ctx, m.Slug)
	if err != nil {
		return err
	}
	if existing != nil {
		return errors.New("矿机标识已存在")
	}
	m.NormalizeDisplayStrings()
	return s.repo.CreateMiner(ctx, m)
}

func (s *Service) UpdateMiner(ctx context.Context, m *Miner) error {
	existing, err := s.repo.FindMinerByID(ctx, m.ID)
	if err != nil {
		return err
	}
	if existing == nil {
		return errors.New("矿机不存在")
	}
	m.NormalizeDisplayStrings()
	return s.repo.UpdateMiner(ctx, m)
}

func (s *Service) DeleteMiner(ctx context.Context, id int64) error {
	existing, err := s.repo.FindMinerByID(ctx, id)
	if err != nil {
		return err
	}
	if existing == nil {
		return errors.New("矿机不存在")
	}
	// 级联删除关联的在架和直购记录
	_ = s.repo.DeleteHostedByMinerID(ctx, id)
	_ = s.repo.DeleteDirectByMinerID(ctx, id)
	return s.repo.DeleteMiner(ctx, id)
}

// ===== 在架矿机 =====

func (s *Service) ListHosted(ctx context.Context, query ListQuery) ([]*HostedMinerDetail, int64, error) {
	items, total, err := s.repo.ListHosted(ctx, query)
	if err != nil {
		return nil, 0, err
	}

	details := make([]*HostedMinerDetail, 0, len(items))
	for _, item := range items {
		detail, err := s.buildHostedDetail(ctx, item)
		if err != nil {
			return nil, 0, err
		}
		details = append(details, detail)
	}
	return details, total, nil
}

// ListFeaturedHosted 获取首页推荐的在架矿机（含矿机基础数据）
func (s *Service) ListFeaturedHosted(ctx context.Context) ([]*HostedMinerDetail, error) {
	items, err := s.repo.ListFeaturedHosted(ctx, 3)
	if err != nil {
		return nil, err
	}

	details := make([]*HostedMinerDetail, 0, len(items))
	for _, item := range items {
		detail, err := s.buildHostedDetail(ctx, item)
		if err != nil {
			return nil, err
		}
		details = append(details, detail)
	}
	return details, nil
}

func (s *Service) GetHostedByID(ctx context.Context, id int64) (*HostedMinerDetail, error) {
	h, err := s.repo.FindHostedByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if h == nil {
		return nil, errors.New("在架矿机不存在")
	}
	return s.buildHostedDetail(ctx, h)
}

func (s *Service) GetHostedBySlug(ctx context.Context, slug string) (*HostedMinerDetail, error) {
	h, err := s.repo.FindHostedBySlug(ctx, slug)
	if err != nil {
		return nil, err
	}
	if h == nil {
		return nil, errors.New("在架矿机不存在")
	}
	return s.buildHostedDetail(ctx, h)
}

func (s *Service) buildHostedDetail(ctx context.Context, h *HostedMiner) (*HostedMinerDetail, error) {
	m, err := s.repo.FindMinerByID(ctx, h.MinerID)
	if err != nil {
		return nil, err
	}
	// 自动计算单位算力价格: price / hashrate_value
	if h.Price > 0 && m != nil && m.HashrateValue > 0 {
		h.UnitPrice = fmt.Sprintf("$%.2f/%s", h.Price/m.HashrateValue, m.HashrateUnit)
	}
	return &HostedMinerDetail{
		HostedMiner: *h,
		MinerBase:   m,
	}, nil
}

func (s *Service) CreateHosted(ctx context.Context, h *HostedMiner) error {
	// 校验关联的矿机存在
	m, err := s.repo.FindMinerByID(ctx, h.MinerID)
	if err != nil {
		return err
	}
	if m == nil {
		return errors.New("关联的矿机不存在")
	}
	// slug 唯一
	existing, err := s.repo.FindHostedBySlug(ctx, h.Slug)
	if err != nil {
		return err
	}
	if existing != nil {
		return errors.New("在架矿机标识已存在")
	}
	// 校验 Location 对应有效的矿场
	if err := s.validateHostedFarmAndModel(h.Location, m.Model); err != nil {
		return err
	}
	return s.repo.CreateHosted(ctx, h)
}

func (s *Service) UpdateHosted(ctx context.Context, h *HostedMiner) error {
	existing, err := s.repo.FindHostedByID(ctx, h.ID)
	if err != nil {
		return err
	}
	if existing == nil {
		return errors.New("在架矿机不存在")
	}
	// 如果 Location 或 MinerID 变了，重新校验
	if h.Location != "" {
		minerID := h.MinerID
		if minerID == 0 {
			minerID = existing.MinerID
		}
		m, _ := s.repo.FindMinerByID(ctx, minerID)
		model := ""
		if m != nil {
			model = m.Model
		}
		if err := s.validateHostedFarmAndModel(h.Location, model); err != nil {
			return err
		}
	}
	return s.repo.UpdateHosted(ctx, h)
}

// validateHostedFarmAndModel checks that Location maps to a valid Farm.Code.
// Model inventory is NOT validated here — operators may configure products
// before physical miners are imported into the farm.
func (s *Service) validateHostedFarmAndModel(location, model string) error {
	if location == "" {
		return nil
	}
	f, err := farm.GetFarmByCode(location)
	if err != nil || f == nil {
		return fmt.Errorf("矿场 %q 不存在，请检查 Location 是否与 Farm Code 一致", location)
	}
	_ = model // inventory check removed — not enforced at product creation time
	return nil
}

func (s *Service) DeleteHosted(ctx context.Context, id int64) error {
	existing, err := s.repo.FindHostedByID(ctx, id)
	if err != nil {
		return err
	}
	if existing == nil {
		return errors.New("在架矿机不存在")
	}
	return s.repo.DeleteHosted(ctx, id)
}

// ===== 矿机直购 =====

func (s *Service) ListDirect(ctx context.Context, query ListQuery) ([]*DirectMinerDetail, int64, error) {
	items, total, err := s.repo.ListDirect(ctx, query)
	if err != nil {
		return nil, 0, err
	}

	details := make([]*DirectMinerDetail, 0, len(items))
	for _, item := range items {
		detail, err := s.buildDirectDetail(ctx, item)
		if err != nil {
			return nil, 0, err
		}
		details = append(details, detail)
	}
	return details, total, nil
}

func (s *Service) GetDirectByID(ctx context.Context, id int64) (*DirectMinerDetail, error) {
	d, err := s.repo.FindDirectByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if d == nil {
		return nil, errors.New("直购矿机不存在")
	}
	return s.buildDirectDetail(ctx, d)
}

func (s *Service) GetDirectBySlug(ctx context.Context, slug string) (*DirectMinerDetail, error) {
	d, err := s.repo.FindDirectBySlug(ctx, slug)
	if err != nil {
		return nil, err
	}
	if d == nil {
		return nil, errors.New("直购矿机不存在")
	}
	return s.buildDirectDetail(ctx, d)
}

func (s *Service) buildDirectDetail(ctx context.Context, d *DirectMiner) (*DirectMinerDetail, error) {
	m, err := s.repo.FindMinerByID(ctx, d.MinerID)
	if err != nil {
		return nil, err
	}
	return &DirectMinerDetail{
		DirectMiner: *d,
		MinerBase:   m,
	}, nil
}

func (s *Service) CreateDirect(ctx context.Context, d *DirectMiner) error {
	m, err := s.repo.FindMinerByID(ctx, d.MinerID)
	if err != nil {
		return err
	}
	if m == nil {
		return errors.New("关联的矿机不存在")
	}
	existing, err := s.repo.FindDirectBySlug(ctx, d.Slug)
	if err != nil {
		return err
	}
	if existing != nil {
		return errors.New("直购矿机标识已存在")
	}
	return s.repo.CreateDirect(ctx, d)
}

func (s *Service) UpdateDirect(ctx context.Context, d *DirectMiner) error {
	existing, err := s.repo.FindDirectByID(ctx, d.ID)
	if err != nil {
		return err
	}
	if existing == nil {
		return errors.New("直购矿机不存在")
	}
	return s.repo.UpdateDirect(ctx, d)
}

func (s *Service) DeleteDirect(ctx context.Context, id int64) error {
	existing, err := s.repo.FindDirectByID(ctx, id)
	if err != nil {
		return err
	}
	if existing == nil {
		return errors.New("直购矿机不存在")
	}
	return s.repo.DeleteDirect(ctx, id)
}
