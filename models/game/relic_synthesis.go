package game

import (
	"bnszs-data/models"
)

// RelicSynthesis 模型
type RelicSynthesis struct {
	models.Record
	Alias              string `bns:"alias;required:true;max:70" json:"alias" xml:"alias,attr"`
	Score              int32 `bns:"score;key:true;required:true;min:1;max:30000" json:"score" xml:"score,attr"`
	RequiredItem       []string `bns:"required-item;repeat:4;max:0" json:"required-item" xml:"required-item,attr"`
	RequiredItemCount  []int16 `bns:"required-item-count;repeat:4;min:-32768;max:32767;default:1" json:"required-item-count" xml:"required-item-count,attr"`
	MoneyCost          int32 `bns:"money-cost;max:2000000000;default:0" json:"money-cost" xml:"money-cost,attr"`
	ResultItem         []string `bns:"result-item;repeat:100;max:0" json:"result-item" xml:"result-item,attr"`
	ResultItemRate     []int16 `bns:"result-item-rate;repeat:100;max:32767;default:0" json:"result-item-rate" xml:"result-item-rate,attr"`
}

// 指定表名
func (RelicSynthesis) TableName() string {
	return "RelicSynthesisData.xml"
}

// 指定版本
func (RelicSynthesis) TableVersion() string {
	return "1.0"
}

