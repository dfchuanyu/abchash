// fix-expired-pools 一次性修复脚本
//
// 背景：在 bug 修复前（详见 rental/cron.go 注释），rental_contracts 到期 cron
// 会因 strategy map 漏 _bb_coin_type 而切池失败，但仍把合同标记成 expired 并
// release 了矿机资源。结果矿机继续跑在用户原矿池上 ——「合同已到期但算力没回来」。
//
// 本脚本扫描所有 expired rental_contracts，按其 resource_no 反查矿机仍在线者，
// 强制推送一次「farm 默认矿池」配置。
//
// 用法：
//   go run ./cmd/fix-expired-pools                # dry-run，仅打印将要处理的资源
//   go run ./cmd/fix-expired-pools --apply        # 真正推送
//   go run ./cmd/fix-expired-pools --apply --since 2026-05-01
//
// 仅处理：
//   - rental_contracts.status='expired'
//   - 关联的 miner_resource 当前 status != 'downline'（避免给已下线矿机白发消息）
//   - farm 配置了 default_pool_url 且 default_pool_coin
//
// 设计取舍：本脚本不依赖矿机当前实际 pool URL 上报（agent 上报 pool URL 这块逻辑
// 不一定可靠），而是「无脑全部推一次默认池」。重复推同样配置对矿机是幂等操作。
package main

import (
	"flag"
	"fmt"
	"log"
	"time"

	"cloud-platform/backend/internal/farm"
	"cloud-platform/backend/internal/shared/config"
	"cloud-platform/backend/internal/shared/db"
	"cloud-platform/backend/internal/shared/rabbitmq"
)

type expiredRow struct {
	ID         int64
	ResourceNo string
	EndDate    time.Time
}

func main() {
	apply := flag.Bool("apply", false, "实际推送默认池配置（不带此标志则仅 dry-run）")
	sinceStr := flag.String("since", "", "只处理 end_date >= 该日期的合同，格式 YYYY-MM-DD（默认全部）")
	flag.Parse()

	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("load config: %v", err)
	}
	if err := db.Init(cfg.Database); err != nil {
		log.Fatalf("init db: %v", err)
	}
	defer db.Close()

	// 推送配置走 RabbitMQ，必须初始化
	if err := rabbitmq.Init(cfg.RabbitMQ); err != nil {
		log.Fatalf("init rabbitmq: %v", err)
	}
	defer rabbitmq.Close()

	var since *time.Time
	if *sinceStr != "" {
		t, err := time.Parse("2006-01-02", *sinceStr)
		if err != nil {
			log.Fatalf("parse --since: %v", err)
		}
		since = &t
	}

	q := db.Engine().SQL(`
		SELECT id, resource_no, end_date
		FROM rental_contracts
		WHERE status = 'expired'
		  AND resource_no IS NOT NULL AND resource_no <> ''
	`)
	if since != nil {
		q = db.Engine().SQL(`
			SELECT id, resource_no, end_date
			FROM rental_contracts
			WHERE status = 'expired'
			  AND resource_no IS NOT NULL AND resource_no <> ''
			  AND end_date >= ?
		`, *since)
	}

	var rows []expiredRow
	if err := q.Find(&rows); err != nil {
		log.Fatalf("query expired contracts: %v", err)
	}

	fmt.Printf("扫描到 %d 条 expired rental_contracts\n", len(rows))
	if *apply {
		fmt.Println(">>> 模式：APPLY（将真实推送 RabbitMQ）")
	} else {
		fmt.Println(">>> 模式：DRY-RUN（仅打印，不推送；用 --apply 真正执行）")
	}

	var ok, skip, fail int
	for _, ct := range rows {
		resource, err := farm.GetMinerResourceByNo(ct.ResourceNo)
		if err != nil || resource == nil {
			fmt.Printf("  [SKIP] contract=%d resource_no=%s 资源不存在\n", ct.ID, ct.ResourceNo)
			skip++
			continue
		}
		if resource.Status == string(farm.MinerResourceDownline) {
			fmt.Printf("  [SKIP] contract=%d resource_no=%s 矿机已下线\n", ct.ID, ct.ResourceNo)
			skip++
			continue
		}
		f, err := farm.GetFarmByID(resource.FarmID)
		if err != nil || f == nil {
			fmt.Printf("  [SKIP] contract=%d resource_no=%s 矿场不存在 farm_id=%d\n", ct.ID, ct.ResourceNo, resource.FarmID)
			skip++
			continue
		}
		if f.DefaultPoolURL == "" || f.DefaultPoolCoin == "" {
			fmt.Printf("  [SKIP] contract=%d resource_no=%s 矿场 %s 漏配默认池\n", ct.ID, ct.ResourceNo, f.Code)
			skip++
			continue
		}

		strategy := map[string]string{
			"_bb_coin_type": f.DefaultPoolCoin,
			"_bb_pool1url":  f.DefaultPoolURL,
			"_bb_pool1user": f.DefaultPoolUser,
			"_bb_pool1pw":   f.DefaultPoolPass,
			"_bb_pool2url":  "",
			"_bb_pool2user": "",
			"_bb_pool2pw":   "",
			"_bb_pool3url":  "",
			"_bb_pool3user": "",
			"_bb_pool3pw":   "",
		}

		if !*apply {
			fmt.Printf("  [DRY ] contract=%d resource_no=%s farm=%s ip=%s coin=%s pool=%s\n",
				ct.ID, ct.ResourceNo, f.Code, resource.IP, f.DefaultPoolCoin, f.DefaultPoolURL)
			ok++
			continue
		}

		if err := farm.SetMinerStrategy(&farm.SetStrategyRequest{
			No:       ct.ResourceNo,
			Strategy: strategy,
		}); err != nil {
			fmt.Printf("  [FAIL] contract=%d resource_no=%s 推送失败：%v\n", ct.ID, ct.ResourceNo, err)
			fail++
			continue
		}
		fmt.Printf("  [OK  ] contract=%d resource_no=%s farm=%s ip=%s 已推送默认池\n",
			ct.ID, ct.ResourceNo, f.Code, resource.IP)
		ok++
	}

	fmt.Printf("\n汇总：成功 %d，跳过 %d，失败 %d\n", ok, skip, fail)
	if !*apply && ok > 0 {
		fmt.Println("（DRY-RUN 模式，未实际推送。确认无误后加 --apply 再次执行）")
	}
}
