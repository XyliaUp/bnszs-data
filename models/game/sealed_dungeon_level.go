package game

import (
	"bnszs-data/models"
)

// SealedDungeonLevel 模型
type SealedDungeonLevel struct {
	models.Record
	SealedLevel      int8 `bns:"sealed-level;key:true;required:true;min:1;max:127" json:"sealed-level" xml:"sealed-level,attr"`
	SealedExp        int64 `bns:"sealed-exp;required:true;max:9223372036854775807" json:"sealed-exp" xml:"sealed-exp,attr"`
	ScrollLevelFont  string `bns:"scroll-level-font;max:256" json:"scroll-level-font" xml:"scroll-level-font,attr"`
}

// 指定表名
func (SealedDungeonLevel) TableName() string {
	return "SealedDungeonLevelData.xml"
}

// 指定版本
func (SealedDungeonLevel) TableVersion() string {
	return "1.1"
}

