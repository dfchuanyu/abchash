package farm

import (
	"cloud-platform/backend/internal/shared/db"
)

// MinerTempInfo holds parsed temperature data for a single miner.
type MinerTempInfo struct {
	MinerID    int64   `json:"miner_id"`
	IP         string  `json:"ip"`
	Hostname   string  `json:"hostname"`
	MinerType  string  `json:"miner_type"`
	FarmID     int64   `json:"farm_id"`
	MaxTemp    float64 `json:"max_temp"`
	Status     string  `json:"status"`
	ChainInfo  string  `json:"chain_info"`
	FanInfo    string  `json:"fan_info"`
	Power      string  `json:"power"`
	GHsAv      float64 `json:"ghsav"`
	TempLevel  string  `json:"temp_level"`
}

// TempDistribution holds aggregated temperature distribution stats.
type TempDistribution struct {
	Normal   int `json:"normal"`
	Warm     int `json:"warm"`
	Hot      int `json:"hot"`
	Critical int `json:"critical"`
	Unknown  int `json:"unknown"`
}

// GetMinersTemperature returns temperature info for all active miners, optionally filtered by farm.
func GetMinersTemperature(farmID int64) ([]MinerTempInfo, *TempDistribution, error) {
	var miners []*MinerResource
	session := db.Engine().NewSession()
	if farmID > 0 {
		session = session.Where("farm_id = ?", farmID)
	}
	session = session.Where("status IN (?, ?)", string(MinerResourceBound), string(MinerResourceUpgrade))
	if err := session.Find(&miners); err != nil {
		return nil, nil, err
	}

	dist := &TempDistribution{}
	infos := make([]MinerTempInfo, 0, len(miners))

	for _, m := range miners {
		info := MinerTempInfo{
			MinerID:   m.ID,
			IP:        m.IP,
			Hostname:  m.Hostname,
			MinerType: m.MinerType,
			FarmID:    m.FarmID,
			Status:    m.Status,
			ChainInfo: m.ChainInfo,
			FanInfo:   m.FanInfo,
			Power:     m.Power,
			GHsAv:     m.GHsAv,
		}

		if m.ChainInfo == "" {
			info.TempLevel = "unknown"
			dist.Unknown++
		} else {
			maxTemp := extractMaxTemp(m.ChainInfo)
			info.MaxTemp = maxTemp
			info.TempLevel = classifyTemp(maxTemp)
			switch info.TempLevel {
			case "normal":
				dist.Normal++
			case "warm":
				dist.Warm++
			case "hot":
				dist.Hot++
			case "critical":
				dist.Critical++
			default:
				dist.Unknown++
			}
		}
		infos = append(infos, info)
	}

	return infos, dist, nil
}

func classifyTemp(temp float64) string {
	if temp <= 0 {
		return "unknown"
	}
	if temp < 65 {
		return "normal"
	}
	if temp < 75 {
		return "warm"
	}
	if temp < 85 {
		return "hot"
	}
	return "critical"
}
