package channel

import (
	"fmt"
	"math/rand"
	"time"

	"cloud-platform/backend/internal/shared/logger"
	"go.uber.org/zap"
)

// BindUserToChannel 注册时绑定用户到渠道
func BindUserToChannel(userID int64, code string) {
	if code == "" {
		return
	}
	ch, err := GetChannelByCode(code)
	if err != nil || ch == nil {
		return
	}
	if ch.Status != string(ChannelStatusActive) {
		return
	}

	link := &ChannelUserLink{
		ChannelID:    ch.ID,
		UserID:       userID,
		RegisteredAt: time.Now(),
	}
	if err := CreateChannelUserLink(link); err != nil {
		logger.Warn("bind user to channel failed",
			zap.Int64("user_id", userID),
			zap.String("channel_code", code),
			zap.Error(err),
		)
	}
}

// CalcAndCreateCommission 支付确认后计算并记录佣金
func CalcAndCreateCommission(userID int64, orderID int64, orderNo string, paidAmount float64) {
	// 防重复：该订单已计算过佣金则跳过
	if existing, _ := GetCommissionByOrderID(orderID); existing != nil {
		return
	}

	link, err := GetChannelUserLinkByUserID(userID)
	if err != nil || link == nil {
		return
	}
	ch, err := GetChannelByID(link.ChannelID)
	if err != nil || ch == nil || ch.Status != string(ChannelStatusActive) {
		return
	}
	if ch.CommissionRate <= 0 {
		return
	}

	commission := paidAmount * ch.CommissionRate
	cc := &ChannelCommission{
		ChannelID:        ch.ID,
		UserID:           userID,
		OrderID:          orderID,
		OrderNo:          orderNo,
		OrderAmount:      paidAmount,
		CommissionAmount: commission,
	}
	if err := CreateChannelCommission(cc); err != nil {
		logger.Error("create channel commission failed",
			zap.Int64("channel_id", ch.ID),
			zap.Int64("order_id", orderID),
			zap.Error(err),
		)
		return
	}
	logger.Info("channel commission created",
		zap.Int64("channel_id", ch.ID),
		zap.Int64("order_id", orderID),
		zap.Float64("commission", commission),
	)
}

// ValidateCodeUnique checks code is not taken
func ValidateCodeUnique(code string) error {
	existing, err := GetChannelByCode(code)
	if err != nil {
		return err
	}
	if existing != nil {
		return fmt.Errorf("渠道标识码 %s 已存在", code)
	}
	return nil
}

// GenerateChannelCode 生成唯一渠道标识码，CH + 6位随机字符
func GenerateChannelCode() (string, error) {
	const letters = "ABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"
	rng := rand.New(rand.NewSource(time.Now().UnixNano()))
	for attempt := 0; attempt < 10; attempt++ {
		b := make([]byte, 6)
		for i := range b {
			b[i] = letters[rng.Intn(len(letters))]
		}
		code := "CH" + string(b)
		existing, err := GetChannelByCode(code)
		if err != nil {
			return "", err
		}
		if existing == nil {
			return code, nil
		}
	}
	return "", fmt.Errorf("无法生成唯一标识码")
}
