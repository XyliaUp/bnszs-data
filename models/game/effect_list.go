package game

import (
	"bnszs-data/models"
)

// EffectList 模型
type EffectList struct {
	models.Record
	Alias              string `bns:"alias;required:true;max:70" json:"alias" xml:"alias,attr"`
	Effect             []string `bns:"effect;repeat:20;max:0" json:"effect" xml:"effect,attr"`
	EffectWeight       []int16 `bns:"effect-weight;repeat:20;max:32767;default:0" json:"effect-weight" xml:"effect-weight,attr"`
	EffectTotalWeight  int32 `bns:"effect-total-weight;min:-2147483647;default:0" json:"effect-total-weight" xml:"effect-total-weight,attr"`
	EffectTotalCount   int8 `bns:"effect-total-count;min:-128;max:127;default:0" json:"effect-total-count" xml:"effect-total-count,attr"`
	DrawEnable         bool `bns:"draw-enable;max:0;default:n" json:"draw-enable" xml:"draw-enable,attr"`
}

// 指定表名
func (EffectList) TableName() string {
	return "EffectListData.xml"
}

// 指定版本
func (EffectList) TableVersion() string {
	return "1.1"
}

