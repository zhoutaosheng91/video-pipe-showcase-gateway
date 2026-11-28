package transform

import (
	"encoding/json"
	"math"
	"strings"
)

// ScaleMoneyJSON 对 JSON 中金额相关字段乘以 factor（仅改展示，不改 tokens 等业务计数）。
func ScaleMoneyJSON(raw []byte, factor float64) ([]byte, error) {
	if factor == 1 || len(raw) == 0 {
		return raw, nil
	}
	var v interface{}
	if err := json.Unmarshal(raw, &v); err != nil {
		return raw, err
	}
	walk(v, factor)
	return json.Marshal(v)
}

func walk(v interface{}, factor float64) {
	switch t := v.(type) {
	case map[string]interface{}:
		for k, val := range t {
			if isMoneyKey(k) {
				if n, ok := asNumber(val); ok {
					t[k] = scaleNumber(n, factor)
					continue
				}
			}
			walk(val, factor)
		}
	case []interface{}:
		for i := range t {
			walk(t[i], factor)
		}
	}
}

func isMoneyKey(key string) bool {
	k := strings.ToLower(strings.TrimSpace(key))
	switch k {
	case "cost_cents", "balance_cents", "held_cents", "balance_after",
		"cash_spend_micro", "topup_micro", "total_topup_micro", "month_topup_micro",
		"available_yuan", "held_yuan", "balance_yuan", "total_topup_yuan",
		"today_spend_yuan", "month_spend_yuan", "month_topup_yuan",
		"amount_yuan":
		return true
	}
	if strings.HasSuffix(k, "_micro") || strings.HasSuffix(k, "_yuan") || strings.HasSuffix(k, "_cents") {
		return true
	}
	if strings.Contains(k, "price_per_1k") || strings.Contains(k, "price_yuan") {
		return true
	}
	return false
}

func asNumber(v interface{}) (float64, bool) {
	switch n := v.(type) {
	case float64:
		return n, true
	case json.Number:
		f, err := n.Float64()
		return f, err == nil
	default:
		return 0, false
	}
}

func scaleNumber(n, factor float64) float64 {
	if n == 0 {
		return 0
	}
	out := n * factor
	if math.Abs(out) < 1e-9 {
		return 0
	}
	// 金额字段多为整数微元；保留 JSON 数字形态
	if math.Mod(out, 1) == 0 {
		return out
	}
	return math.Round(out*1e6) / 1e6
}