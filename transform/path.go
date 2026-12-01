package transform

import (
	"net/http"
	"strings"
)

// ShouldTransformResponse 仅对「读接口 + 含费用/单价」的管理端路径做响应改写。
func ShouldTransformResponse(method, path string) bool {
	if strings.HasPrefix(path, "/showcase/") || strings.HasPrefix(path, "/api/showcase/") {
		return false
	}
	if method != http.MethodGet && method != http.MethodHead {
		return false
	}
	p := strings.ToLower(strings.TrimSpace(path))
	p = strings.TrimPrefix(p, "/api")
	if !strings.HasPrefix(p, "/admin/") && !strings.HasPrefix(p, "/customer/") {
		return false
	}
	// 任务、日志、Provider 等仅透传（不含聚合金额或含内部成本）
	if strings.Contains(p, "/admin/tasks") ||
		strings.Contains(p, "/admin/providers") ||
		strings.Contains(p, "/admin/request-logs") ||
		strings.Contains(p, "/admin/asset-credentials") ||
		strings.Contains(p, "/admin/routing") ||
		strings.Contains(p, "/admin/settings") ||
		strings.Contains(p, "/admin/verifications") ||
		strings.Contains(p, "/admin/metrics/") {
		return false
	}
	return strings.Contains(p, "/billing") ||
		strings.Contains(p, "/chat/wallets") ||
		strings.Contains(p, "/chat/billing-logs") ||
		strings.Contains(p, "/chat/topup-logs") ||
		strings.Contains(p, "/chat/models") ||
		strings.Contains(p, "/dashboard/") ||
		strings.Contains(p, "/finance") ||
		strings.Contains(p, "/credit") ||
		strings.Contains(p, "/discount") ||
		strings.Contains(p, "/resource-packs")
}