package history

import (
	"github.com/jundaychan/spotlight-mapi/model"
	"github.com/jundaychan/spotlight-mapi/util"
)

// ListRequest 历史操作记录 API Request
type ListRequest struct {
	// AdvertiserID 品牌方ID
	AdvertiserID uint64 `json:"advertiser_id,omitempty"`
	// StartTime 开始时间，格式需为yyyy-mm-dd，最早为90天前
	StartTime string `json:"start_time,omitempty"`
	// EndTime 结束时间，格式需为yyyy-mm-dd
	EndTime string `json:"end_time,omitempty"`
	// Page 第几页，默认为1
	Page int `json:"page,omitempty"`
	// PageSize 页大小，默认为20，最大50
	PageSize int `json:"page_size,omitempty"`
	// IDs 操作对象ID，仅当操作层级为计划、单元、创意、关键词时可传值 最多50个
	IDs []uint64 `json:"ids,omitempty"`
	// Name 操作对象名称
	Name string `json:"name,omitempty"`
	// OptType 操作内容，默认为-1。0 是「新建」，所以用指针（裸 int 时 0 会被 omitempty 吃掉、变成查全部）：
	// -1:全部 0:新建 1:删除 2:启动 3:暂停 4:修改名称 5:修改 6:修改推广日期 7:修改出价方式 8:修改推广地域
	// 9:修改出价 10:修改匹配模式 11:商品投放 12:修改性别定向 13:修改年龄定向 14:修改地域定向 15:修改兴趣定向
	// 16:修改展示出价 17:修改日预算 18:修改状态 19:修改拓词方式 20:修改推广时段 21:修改设备定向 22:修改账户日预算
	// 23:新建抢排名 24:修改抢排名 25:弃用抢排名 26:开启/关闭节假日预算上涨 27:投放目标 28:修改目标转化成本
	// 29:修改转化类型 30:开启/关闭智能出价功能 31:开启/关闭封面优选 32:重新送审 33:设置定时任务预算
	// 34:修改搜索追投出价 35:开启/关闭搜索追投 36:开启/关闭全站智投 37:修改开屏创意 38:开启/关闭标题优选
	// 39:开启/关闭搜索快投 40:修改快投定向拓展 41:修改快投出价系数 42:修改快投配置 43:设置定时任务限制预算
	// 44:设置定时任务预算状态 45:发起账户授权 46:确认账户授权 47:线索编辑 48:线索下载 49:短信配置 50:API编辑
	// 51:报表下载 52:合作授权 53:登录 54:附身登录 55:新增定向包 56:编辑定向包 57:查看明文
	// 58:开启精准包含/关闭精准包含 59:选择目标位次 60:启用/不启用自动优化 61:设置智能拓词 62:不溢价/自定义
	// 63:批量开启/关闭智能创意 64:设置定向拓展 65:已知晓开票流程 66:搜索出价系数 67:计划添加到广告组
	// 68:被广告组删除 69:开启一键起量 70:关闭一键起量 71:修改起量预算 72:修改起量周期 73:修改起量时间
	// 74:修改起量时长 75:开启/关闭一键起量 76:开启/关闭直播快投 77:修改直播快投出价 78:修改手机价格定向
	// 79:修改否定关键词 80:修改反定向 119:开启/关闭AI智能笔记
	OptType *int `json:"opt_type,omitempty"`
	// Level 操作层级，-1:全部 0:账户 1:计划 2:单元 3:创意 4:关键词 5:定向 6:工具 7:报表 8:广告组 默认为-1
	Level *int `json:"level,omitempty"`
}

// Encode implement PostRequest interface
func (r ListRequest) Encode() []byte {
	return util.JSONMarshal(r)
}

// ListResponse 历史操作记录 API Response
type ListResponse struct {
	model.BaseResponse
	Data *ListResult `json:"data,omitempty"`
}

// ListResult 历史操作记录结果
type ListResult struct {
	// Total 总记录数
	Total int64 `json:"total"`
	// TotalPage 总页数
	TotalPage int64 `json:"total_page"`
	// HistoryList 操作记录
	HistoryList []OperateRecord `json:"history_list,omitempty"`
}

// OperateRecord 操作记录
type OperateRecord struct {
	// ID 操作记录ID
	ID uint64 `json:"id"`
	// OptTime 操作时间，示例：2025-01-01 00:00:00
	OptTime string `json:"opt_time,omitempty"`
	// OptAccountName 操作人
	OptAccountName string `json:"opt_account_name,omitempty"`
	// OptIP ip地址
	OptIP string `json:"opt_ip,omitempty"`
	// OptLevelName 操作层级
	OptLevelName string `json:"opt_level_name,omitempty"`
	// OptObject 操作对象
	OptObject string `json:"opt_object,omitempty"`
	// OptObjectID 操作对象ID
	OptObjectID model.Uint64 `json:"opt_object_id"`
	// OptTypeName 操作内容
	OptTypeName string `json:"opt_type_name,omitempty"`
	// OldValue 操作前
	OldValue string `json:"old_value,omitempty"`
	// NewValue 操作后
	NewValue string `json:"new_value,omitempty"`
}
