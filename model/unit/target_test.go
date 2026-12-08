package unit

import (
	"encoding/json"
	"strings"
	"testing"
)

// 地域意图文档里 int / string 两种写法都有：两种都得能解进编辑单元请求，并原样发出去。
// 曾经定成 string，前端按 int 发 0/2，编辑单元整条在反序列化就失败。
func TestTargetConfigCityIntentAcceptsIntAndString(t *testing.T) {
	for _, v := range []string{`2`, `"2"`} {
		var r UpdateRequest
		in := `{"unit_id":1,"target_config":{"search_target_city_intent":` + v + `,"recommended":{"high_potential":"x"}}}`
		if err := json.Unmarshal([]byte(in), &r); err != nil {
			t.Fatalf("%s 解不出来: %v", v, err)
		}
		out, _ := json.Marshal(r)
		if !strings.Contains(string(out), `"search_target_city_intent":`+v) {
			t.Errorf("%s 没有原样发出去: %s", v, out)
		}
	}
}
