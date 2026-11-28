package mod_data

import (
	"sync"
	"time"
)

// Mods 数据
var Mods sync.Map

type ModItem struct {
	Name   string // 模块名称
	Modify bool   `json:"-"` // 是否有改动，没存盘
}

// ModDb 用户模块
type ModDb struct {
	// 基础数据
	Uid int `json:"uid"` // 账号uid[key]

	Field   string     `json:"field"` // 字段名[db]
	ModList []*ModItem `json:"-"`     // 模块数据[db]
	Ver     int        `json:"ver"`   // 数据版本[db]

	// 状态
	IsInit   bool `json:"-"` // 是否初始化
	IsModify bool `json:"-"` // 全局数据是否修改

	CreatedAt  time.Time `json:"created_at"` // 创建时间
	UpdatedAt  time.Time `json:"updated_at"` // 数据更新时间[db]
	LastReadAt time.Time `json:"-"`          // 最后读取时间 是否删缓存
	LastSaveAt time.Time `json:"-"`          // 最近保存时间
}
