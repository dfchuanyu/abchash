package strategy

import (
	"fmt"

	"cloud-platform/backend/internal/farm"
	"cloud-platform/backend/internal/shared/logger"

	"go.uber.org/zap"
)

// ===== Coin Service =====

func ListCoins() ([]*Coin, error) {
	return GetAllCoins("active")
}

// ===== Pool Service =====

func ListPools(coinCode string) ([]*Pool, error) {
	return GetPools(coinCode)
}

// ===== Strategy Service =====

func ListUserStrategies(userID int64) ([]*Strategy, error) {
	return GetStrategiesByUserID(userID)
}

func GetUserStrategy(userID int64, strategyID int64) (*Strategy, error) {
	s, err := GetStrategyByID(strategyID)
	if err != nil {
		return nil, err
	}
	if s == nil || s.UserID != userID {
		return nil, fmt.Errorf("strategy not found")
	}
	return s, nil
}

func CreateUserStrategy(userID int64, req *CreateStrategyRequest) (*Strategy, error) {
	coin, err := GetCoinByCode(req.CoinCode)
	if err != nil || coin == nil {
		return nil, fmt.Errorf("unsupported coin: %s", req.CoinCode)
	}

	s := &Strategy{
		UserID:       userID,
		Name:         req.Name,
		CoinCode:     req.CoinCode,
		Pool1URL:     req.Pool1URL,
		Pool1User:    req.Pool1User,
		Pool1Pass:    req.Pool1Pass,
		Pool2URL:     req.Pool2URL,
		Pool2User:    req.Pool2User,
		Pool2Pass:    req.Pool2Pass,
		Pool3URL:     req.Pool3URL,
		Pool3User:    req.Pool3User,
		Pool3Pass:    req.Pool3Pass,
		Freq:         req.Freq,
		RunMode:      req.RunMode,
		Voltage:      req.Voltage,
		SramVoltage:  req.SramVoltage,
		FanCustomize: req.FanCustomize,
		FanFront:     req.FanFront,
		FanBack:      req.FanBack,
		Status:       string(StrategyStatusActive),
	}
	if s.Pool1Pass == "" {
		s.Pool1Pass = "x"
	}

	if err := CreateStrategy(s); err != nil {
		return nil, err
	}
	return s, nil
}

func UpdateUserStrategy(userID int64, strategyID int64, req *UpdateStrategyRequest) (*Strategy, error) {
	s, err := GetStrategyByID(strategyID)
	if err != nil {
		return nil, err
	}
	if s == nil || s.UserID != userID {
		return nil, fmt.Errorf("strategy not found")
	}

	if req.Name != "" {
		s.Name = req.Name
	}
	if req.CoinCode != "" {
		coin, err := GetCoinByCode(req.CoinCode)
		if err != nil || coin == nil {
			return nil, fmt.Errorf("unsupported coin: %s", req.CoinCode)
		}
		s.CoinCode = req.CoinCode
	}
	if req.Pool1URL != "" {
		s.Pool1URL = req.Pool1URL
	}
	if req.Pool1User != "" {
		s.Pool1User = req.Pool1User
	}
	if req.Pool1Pass != "" {
		s.Pool1Pass = req.Pool1Pass
	}
	s.Pool2URL = req.Pool2URL
	s.Pool2User = req.Pool2User
	s.Pool2Pass = req.Pool2Pass
	s.Pool3URL = req.Pool3URL
	s.Pool3User = req.Pool3User
	s.Pool3Pass = req.Pool3Pass
	s.Freq = req.Freq
	s.RunMode = req.RunMode
	s.Voltage = req.Voltage
	s.SramVoltage = req.SramVoltage
	s.FanCustomize = req.FanCustomize
	s.FanFront = req.FanFront
	s.FanBack = req.FanBack

	if err := UpdateStrategy(s); err != nil {
		return nil, err
	}

	go syncStrategyToMiners(s)

	return s, nil
}

// syncStrategyToMiners pushes the updated strategy config to all miners
// whose active contracts reference this strategy.
func syncStrategyToMiners(s *Strategy) {
	contracts, err := GetActiveContractsByStrategyID(s.ID)
	if err != nil {
		logger.Error("failed to query contracts for strategy sync",
			zap.Int64("strategy_id", s.ID),
			zap.Error(err),
		)
		return
	}
	if len(contracts) == 0 {
		return
	}

	minerConf := s.BuildMinerConf()
	var successCount, failCount int
	for _, c := range contracts {
		if c.ResourceNo == "" {
			continue
		}
		email := ""
		if u, _ := getUserByID(c.UserID); u != nil {
			email = u.Email
		}
		if err := farm.SetMinerStrategy(&farm.SetStrategyRequest{
			No:       c.ResourceNo,
			Email:    email,
			Strategy: minerConf,
		}); err != nil {
			failCount++
			logger.Warn("sync strategy to miner failed",
				zap.String("resource_no", c.ResourceNo),
				zap.Error(err),
			)
		} else {
			successCount++
		}
	}
	logger.Info("strategy sync completed",
		zap.Int64("strategy_id", s.ID),
		zap.String("strategy_name", s.Name),
		zap.Int("total", len(contracts)),
		zap.Int("success", successCount),
		zap.Int("failed", failCount),
	)
}

func DeleteUserStrategy(userID int64, strategyID int64) error {
	s, err := GetStrategyByID(strategyID)
	if err != nil {
		return err
	}
	if s == nil || s.UserID != userID {
		return fmt.Errorf("strategy not found")
	}
	return DeleteStrategy(strategyID)
}
