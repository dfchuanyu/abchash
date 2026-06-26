package miner

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"

	"cloud-platform/backend/internal/shared/db"
	"cloud-platform/backend/internal/shared/logger"
)

// NormalizeDisplayStrings syncs Hashrate/Power/Efficiency display strings from value+unit fields.
// If value is 0, keeps the existing display string as fallback.
func (m *Miner) NormalizeDisplayStrings() {
	if m.HashrateValue > 0 {
		m.Hashrate = fmt.Sprintf("%s %s", formatNum(m.HashrateValue), m.HashrateUnit)
	}
	if m.PowerValue > 0 {
		m.Power = fmt.Sprintf("%s %s", formatNum(m.PowerValue), m.PowerUnit)
	}
	if m.EfficiencyValue > 0 {
		m.Efficiency = fmt.Sprintf("%s %s", formatNum(m.EfficiencyValue), m.EfficiencyUnit)
	}
}

func formatNum(v float64) string {
	// Remove trailing zeros but keep at least one decimal if fractional.
	s := strconv.FormatFloat(v, 'f', -1, 64)
	return s
}

// ===== 数据迁移：从旧 varchar 字段解析 value + unit =====

func parseHashrate(raw string) (float64, string, bool) {
	raw = strings.TrimSpace(raw)
	if raw == "" || raw == "0" {
		return 0, "", false
	}
	// Match: "16G", "16 GH/s", "16GH/s", "2.2G", "33 MH/s"
	re := regexp.MustCompile(`^([\d.]+)\s*([GMTH][Hh]?(?:/[Ss])?|[GMTH])$`)
	matches := re.FindStringSubmatch(raw)
	if matches == nil {
		if v, err := strconv.ParseFloat(raw, 64); err == nil {
			return v, "", false
		}
		return 0, "", false
	}
	v, _ := strconv.ParseFloat(matches[1], 64)
	unit := strings.ToUpper(matches[2])
	// Normalize bare letters
	switch unit {
	case "G", "GH", "GH/S":
		unit = "G"
	case "M", "MH", "MH/S":
		unit = "M"
	case "T", "TH", "TH/S":
		unit = "T"
	}
	return v, unit, true
}

func parsePower(raw string) (float64, string, bool) {
	raw = strings.TrimSpace(raw)
	if raw == "" || raw == "0" {
		return 0, "", false
	}
	// Match: "3725W", "3725 W", "500", "3.7 kW"
	re := regexp.MustCompile(`^([\d.]+)\s*([Kk]?[Ww])?$`)
	matches := re.FindStringSubmatch(raw)
	if matches == nil {
		return 0, "", false
	}
	v, _ := strconv.ParseFloat(matches[1], 64)
	unit := strings.ToUpper(matches[2])
	if unit == "" {
		unit = "W" // default
	}
	if strings.HasPrefix(unit, "K") {
		v *= 1000
		unit = "W"
	}
	return v, unit, true
}

func parseEfficiency(raw string) (float64, string, bool) {
	raw = strings.TrimSpace(raw)
	if raw == "" || raw == "0" {
		return 0, "", false
	}
	// Match: "229J/GH", "229 J/GH", "185J/G", "0.23 J/MH"
	re := regexp.MustCompile(`^([\d.]+)\s*[Jj]/([GMTH][Hh]?)$`)
	matches := re.FindStringSubmatch(raw)
	if matches == nil {
		if v, err := strconv.ParseFloat(raw, 64); err == nil {
			return v, "", false
		}
		return 0, "", false
	}
	v, _ := strconv.ParseFloat(matches[1], 64)
	unit := "J/" + strings.ToUpper(matches[2])
	// Normalize: GH→GH, G→GH, MH→MH, etc.
	switch strings.ToUpper(matches[2]) {
	case "G":
		unit = "J/GH"
	case "M":
		unit = "J/MH"
	case "T":
		unit = "J/TH"
	case "GH":
		unit = "J/GH"
	case "MH":
		unit = "J/MH"
	case "TH":
		unit = "J/TH"
	}
	return v, unit, true
}

// MigrateMinerUnits parses old varchar display fields and backfills value+unit columns.
// Safe to call multiple times — only updates rows where value is 0 and display string has data.
func MigrateMinerUnits() (int, error) {
	engine := db.Engine()
	if engine == nil {
		return 0, fmt.Errorf("database not initialized")
	}

	var miners []*Miner
	if err := engine.Where("hashrate_value = 0 OR power_value = 0 OR efficiency_value = 0").Find(&miners); err != nil {
		return 0, fmt.Errorf("failed to query miners for migration: %w", err)
	}

	updated := 0
	for _, m := range miners {
		changed := false

		if m.HashrateValue == 0 && m.Hashrate != "" {
			if v, u, ok := parseHashrate(m.Hashrate); ok {
				m.HashrateValue = v
				m.HashrateUnit = u
				changed = true
			}
		}
		if m.PowerValue == 0 && m.Power != "" {
			if v, u, ok := parsePower(m.Power); ok {
				m.PowerValue = v
				m.PowerUnit = u
				changed = true
			}
		}
		if m.EfficiencyValue == 0 && m.Efficiency != "" {
			if v, u, ok := parseEfficiency(m.Efficiency); ok {
				m.EfficiencyValue = v
				m.EfficiencyUnit = u
				changed = true
			}
		}

		if changed {
			m.NormalizeDisplayStrings()
			if _, err := engine.ID(m.ID).Cols("hashrate_value", "hashrate_unit",
				"power_value", "power_unit",
				"efficiency_value", "efficiency_unit",
				"hashrate", "power", "efficiency").Update(m); err != nil {
				logger.Warn(fmt.Sprintf("migrate miner %d (%s): %v", m.ID, m.Slug, err))
				continue
			}
			updated++
		}
	}

	return updated, nil
}
