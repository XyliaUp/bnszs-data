package game

import (
	"bnszs-data/models"
)

// RandomDistribution 模型
type RandomDistribution struct {
	models.Record
	Alias        string `bns:"alias;required:true;max:70" json:"alias" xml:"alias,attr"`
	Weight       []int16 `bns:"weight;repeat:101;min:-32768;max:32767;default:0" json:"weight" xml:"weight,attr"`
	TotalWeight  int32 `bns:"total-weight;min:-2147483647;default:0" json:"total-weight" xml:"total-weight,attr"`
}

// 指定表名
func (RandomDistribution) TableName() string {
	return "RandomDistributionData.xml"
}

// 指定版本
func (RandomDistribution) TableVersion() string {
	return "0.4"
}

