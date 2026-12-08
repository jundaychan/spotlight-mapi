package realtime

import (
	"encoding/json"
	"strings"
	"testing"
)

// TestRealtimeUpstreamKeys 锁住 2026-12 按文档改正的键名：旧 tag 拼错时这些字段恒为零值/从未发出。
func TestRealtimeUpstreamKeys(t *testing.T) {
	var resp CreativityResponse
	raw := `{"creativity_dtos":[{"base_creativity_dto":{"creativity_id":9,"creativity_enable":1},
		"base_campaign_dto":{"campaign_enable":1,"constraint_type":5,"time_period_type":1},
		"hourly_data":[{"fee":"1.5"}]}]}`
	if err := json.Unmarshal([]byte(raw), &resp); err != nil {
		t.Fatal(err)
	}
	e := resp.CreativityDTOs[0]
	if e.BaseCreativityDTO == nil || e.BaseCreativityDTO.CreativityID != 9 || e.BaseCreativityDTO.CreativityEnable != 1 {
		t.Fatalf("base_creativity_dto 没解出来: %+v", e.BaseCreativityDTO)
	}
	if c := e.BaseCampaignDTO; c.CampaignEnable != 1 || c.ConstraintType != 5 || c.TimePeriodType != 1 {
		t.Errorf("base_campaign_dto: %+v", c)
	}
	if len(e.HourlyData) != 1 || e.HourlyData[0].Fee != 1.5 {
		t.Errorf("hourly_data: %+v", e.HourlyData)
	}

	b := string(CampaignRequest{MarketingTargetList: []int{4}, MigrationStatusList: []int{0}, DataCaliber: new(int)}.Encode())
	for _, k := range []string{`"marketing_target_list":[4]`, `"migration_status_list":[0]`, `"data_caliber":0`} {
		if !strings.Contains(b, k) {
			t.Errorf("请求缺 %s: %s", k, b)
		}
	}
}
