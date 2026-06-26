package main

import (
	"encoding/json"
	"fmt"
	"os"

	"cloud-platform/backend/internal/app"
	"cloud-platform/backend/internal/farm"
)

func main() {
	application, err := app.New()
	if err != nil {
		fmt.Printf("Failed to init app: %v\n", err)
		os.Exit(1)
	}

	// The original miner_conf from DB
	strategy := map[string]string{
		"_bb_coin_type":                  "LTC",
		"_bb_debug":                      "false",
		"_bb_ema":                        "3",
		"_bb_fan_customize_switch":       "false",
		"_bb_fan_customize_value_back":   "",
		"_bb_fan_customize_value_front":  "",
		"_bb_freq":                       "2225",
		"_bb_nobeeper":                   "",
		"_bb_notempoverctrl":             "false",
		"_bb_pool1pw":                    "123",
		"_bb_pool1url":                   "stratum+tcp://ltc.f2pool.com:3335",
		"_bb_pool1user":                  "chiing88.001",
		"_bb_pool2pw":                    "123",
		"_bb_pool2url":                   "stratum+tcp://ltc.f2pool.com:3335",
		"_bb_pool2user":                  "chiing88.001",
		"_bb_pool3pw":                    "",
		"_bb_pool3url":                   "",
		"_bb_pool3user":                  "",
		"_bb_runmode":                    "0",
		"_bb_voltage_customize_value":    "",
	}

	resourceNos := []string{"RC1782200009453220", "RC1782200009466221"}

	for _, no := range resourceNos {
		fmt.Printf("Pushing strategy to %s ...\n", no)
		err := farm.SetMinerStrategy(&farm.SetStrategyRequest{
			No:       no,
			Strategy: strategy,
		})
		if err != nil {
			fmt.Printf("  ❌ Failed: %v\n", err)
		} else {
			fmt.Printf("  ✅ Done\n")
		}
	}

	// Print the strategy that was pushed
	pretty, _ := json.MarshalIndent(strategy, "", "  ")
	fmt.Printf("\nPushed config:\n%s\n", string(pretty))

	_ = application
}
