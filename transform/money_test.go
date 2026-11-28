package transform

import (
	"encoding/json"
	"testing"
)

func TestScaleMoneyJSON(t *testing.T) {
	in := []byte(`{"data":{"cash_spend_micro":1000000,"cash_spend_yuan":1,"total_tokens":99,"video_price_per_1k":46000}}`)
	out, err := ScaleMoneyJSON(in, 1.5)
	if err != nil {
		t.Fatal(err)
	}
	var m map[string]interface{}
	if err := json.Unmarshal(out, &m); err != nil {
		t.Fatal(err)
	}
	data := m["data"].(map[string]interface{})
	if data["total_tokens"].(float64) != 99 {
		t.Fatalf("tokens should not change")
	}
	if data["cash_spend_micro"].(float64) != 1500000 {
		t.Fatalf("micro got %v", data["cash_spend_micro"])
	}
	if data["video_price_per_1k"].(float64) != 69000 {
		t.Fatalf("price got %v", data["video_price_per_1k"])
	}
}

func TestShouldTransformTasksNo(t *testing.T) {
	if ShouldTransformResponse("GET", "/api/admin/tasks") {
		t.Fatal("tasks should passthrough")
	}
	if !ShouldTransformResponse("GET", "/api/admin/billing/usage") {
		t.Fatal("billing should transform")
	}
}