package rental

import (
	"strings"
	"testing"

	"cloud-platform/backend/internal/farm"
)

// 这个测试覆盖了线上 bug：租赁到期后未切换默认矿池。
// 根因是 strategy map 漏了 _bb_coin_type，导致下游 farm.SetMinerStrategy 拒绝消息。
// 这里固化"必须包含 _bb_coin_type"这条契约，防止回归。
func TestBuildDefaultPoolStrategy(t *testing.T) {
	tests := []struct {
		name      string
		farm      *farm.Farm
		wantErr   string // 子串匹配，空 = 不应报错
		wantKeys  []string
		wantCoin  string
		wantURL   string
		wantUser  string
		wantPass  string
		wantEmpty []string // 这些 key 必须存在且为空（清空 pool2/3）
	}{
		{
			name: "正常路径：完整配置生成 9 个 pool 字段 + _bb_coin_type",
			farm: &farm.Farm{
				Code:            "FARM01",
				DefaultPoolURL:  "stratum+tcp://btc.example.com:3333",
				DefaultPoolUser: "abchash.default",
				DefaultPoolPass: "x",
				DefaultPoolCoin: "btc",
			},
			wantKeys: []string{
				"_bb_coin_type",
				"_bb_pool1url", "_bb_pool1user", "_bb_pool1pw",
				"_bb_pool2url", "_bb_pool2user", "_bb_pool2pw",
				"_bb_pool3url", "_bb_pool3user", "_bb_pool3pw",
			},
			wantCoin:  "btc",
			wantURL:   "stratum+tcp://btc.example.com:3333",
			wantUser:  "abchash.default",
			wantPass:  "x",
			wantEmpty: []string{"_bb_pool2url", "_bb_pool2user", "_bb_pool2pw", "_bb_pool3url", "_bb_pool3user", "_bb_pool3pw"},
		},
		{
			name: "缺 DefaultPoolURL：报错，阻断到期流程",
			farm: &farm.Farm{
				Code:            "FARM02",
				DefaultPoolCoin: "btc",
			},
			wantErr: "missing default pool config",
		},
		{
			name: "缺 DefaultPoolCoin：报错，阻断到期流程（这就是线上 bug 的根因）",
			farm: &farm.Farm{
				Code:           "FARM03",
				DefaultPoolURL: "stratum+tcp://btc.example.com:3333",
			},
			wantErr: "missing default pool config",
		},
		{
			name:    "farm 为 nil：报错",
			farm:    nil,
			wantErr: "farm is nil",
		},
		{
			name: "空密码合法（部分匿名池支持）",
			farm: &farm.Farm{
				Code:            "FARM04",
				DefaultPoolURL:  "stratum+tcp://btc.example.com:3333",
				DefaultPoolUser: "abchash.default",
				DefaultPoolPass: "",
				DefaultPoolCoin: "btc",
			},
			wantCoin: "btc",
			wantURL:  "stratum+tcp://btc.example.com:3333",
			wantUser: "abchash.default",
			wantPass: "",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := buildDefaultPoolStrategy(tc.farm)

			if tc.wantErr != "" {
				if err == nil {
					t.Fatalf("expected error containing %q, got nil", tc.wantErr)
				}
				if !strings.Contains(err.Error(), tc.wantErr) {
					t.Fatalf("expected error containing %q, got %q", tc.wantErr, err.Error())
				}
				if got != nil {
					t.Fatalf("expected nil map on error, got %v", got)
				}
				return
			}

			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}

			// 关键契约：必须含 _bb_coin_type（线上 bug 就是这里漏了）
			if got["_bb_coin_type"] == "" {
				t.Fatalf("_bb_coin_type must not be empty — this was the original bug")
			}

			for _, k := range tc.wantKeys {
				if _, ok := got[k]; !ok {
					t.Errorf("missing required key %q in strategy map", k)
				}
			}

			if tc.wantCoin != "" && got["_bb_coin_type"] != tc.wantCoin {
				t.Errorf("_bb_coin_type = %q, want %q", got["_bb_coin_type"], tc.wantCoin)
			}
			if tc.wantURL != "" && got["_bb_pool1url"] != tc.wantURL {
				t.Errorf("_bb_pool1url = %q, want %q", got["_bb_pool1url"], tc.wantURL)
			}
			if tc.wantUser != "" && got["_bb_pool1user"] != tc.wantUser {
				t.Errorf("_bb_pool1user = %q, want %q", got["_bb_pool1user"], tc.wantUser)
			}
			if got["_bb_pool1pw"] != tc.wantPass {
				t.Errorf("_bb_pool1pw = %q, want %q", got["_bb_pool1pw"], tc.wantPass)
			}

			for _, k := range tc.wantEmpty {
				v, ok := got[k]
				if !ok {
					t.Errorf("expected key %q to be present (even if empty)", k)
				}
				if v != "" {
					t.Errorf("expected key %q to be empty, got %q", k, v)
				}
			}
		})
	}
}
