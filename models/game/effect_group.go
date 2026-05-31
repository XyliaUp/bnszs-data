package game

import (
	"bnszs-data/models"
)

// EffectGroup 模型
type EffectGroup struct {
	models.Record
	Alias   string `bns:"alias;required:true;max:70" json:"alias" xml:"alias,attr"`
	Effect  []string `bns:"effect;repeat:8;max:0" json:"effect" xml:"effect,attr"`
}

// 指定表名
func (EffectGroup) TableName() string {
	return "EffectGroupData.xml"
}

// 指定版本
func (EffectGroup) TableVersion() string {
	return "0.7"
}

