package game

import (
	"bnszs-data/models"
)

// BadgeSynthesisCost 模型
type BadgeSynthesisCost struct {
	models.Record
	Alias              string `bns:"alias;required:true;max:70" json:"alias" xml:"alias,attr"`
	Score              int32 `bns:"score;key:true;required:true;min:1;max:300000" json:"score" xml:"score,attr"`
	RequiredItem       []string `bns:"required-item;repeat:8;max:0" json:"required-item" xml:"required-item,attr"`
	RequiredItemCount  []int16 `bns:"required-item-count;repeat:8;max:1000;default:0" json:"required-item-count" xml:"required-item-count,attr"`
	MoneyCost          int32 `bns:"money-cost;max:2000000000;default:0" json:"money-cost" xml:"money-cost,attr"`
}

// 指定表名
func (BadgeSynthesisCost) TableName() string {
	return "BadgeSynthesisCostData.xml"
}

// 指定版本
func (BadgeSynthesisCost) TableVersion() string {
	return "1.0"
}

