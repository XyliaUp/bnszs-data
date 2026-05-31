package game

import (
	"bnszs-data/models"
)

// BadgeSetItem 模型
type BadgeSetItem struct {
	models.Record
	Alias   string `bns:"alias;required:true;max:70" json:"alias" xml:"alias,attr"`
	Score   int32 `bns:"score;key:true;required:true;min:1;max:30000" json:"score" xml:"score,attr"`
	Effect  []string `bns:"effect;repeat:2;max:0" json:"effect" xml:"effect,attr"`
	Name2   string `bns:"name2;max:0" json:"name2" xml:"name2,attr"`
}

// 指定表名
func (BadgeSetItem) TableName() string {
	return "BadgeSetItemData.xml"
}

// 指定版本
func (BadgeSetItem) TableVersion() string {
	return "0.1"
}

