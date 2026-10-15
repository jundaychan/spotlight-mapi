package model

import (
	"encoding/json"
	"math"
	"testing"
)

// Float64 解百分比：修复前 "12.5%" 被少解析一位（→ 0.12），异常值直接 panic。
func TestFloat64ParsesPercentCorrectly(t *testing.T) {
	cases := []struct {
		name string
		raw  string
		want float64
	}{
		{"正常百分比", `"12.5%"`, 0.125},
		{"整数百分比", `"30%"`, 0.30},
		{"负百分比", `"-1%"`, -0.01},
		{"带千分位的数字", `"1,234.5"`, 1234.5},
		{"普通数字", `"88.8"`, 88.8},
		{"裸数字", `42`, 42},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			var got Float64
			if err := json.Unmarshal([]byte(c.raw), &got); err != nil {
				t.Fatalf("解析 %s 失败: %v", c.raw, err)
			}
			if math.Abs(float64(got)-c.want) > 1e-9 {
				t.Fatalf("解析 %s = %v，want %v", c.raw, float64(got), c.want)
			}
		})
	}
}

// 聚光真实返回过的异常值：必须不 panic（值取 0 即可）。
func TestFloat64DoesNotPanicOnBadInput(t *testing.T) {
	for _, raw := range []string{`"%"`, `""`, `"%12"`, `"-"`} {
		t.Run(raw, func(t *testing.T) {
			defer func() {
				if r := recover(); r != nil {
					t.Fatalf("解析 %s 不该 panic，得到 %v", raw, r)
				}
			}()
			var got Float64
			_ = json.Unmarshal([]byte(raw), &got)
		})
	}
}

// 其余「字符串包数字」类型有同样的越界模式，空串同样不能 panic。
func TestNumericTypesTolerateEmptyString(t *testing.T) {
	targets := map[string]any{
		"Int64": new(Int64), "Int": new(Int), "Uint64": new(Uint64), "Bool": new(Bool),
	}
	for name, v := range targets {
		t.Run(name, func(t *testing.T) {
			defer func() {
				if r := recover(); r != nil {
					t.Fatalf("%s 解析空串不该 panic，得到 %v", name, r)
				}
			}()
			_ = json.Unmarshal([]byte(`""`), v)
		})
	}
}
