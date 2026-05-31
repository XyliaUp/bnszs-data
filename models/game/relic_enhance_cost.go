package game

import (
	"bnszs-data/models"
)

// RelicEnhanceCost 模型
type RelicEnhanceCost struct {
	models.Record
	Alias                          string `bns:"alias;required:true;max:70" json:"alias" xml:"alias,attr"`
	EnhanceMoney                   int32 `bns:"enhance-money;default:0" json:"enhance-money" xml:"enhance-money,attr"`
	EnhanceRequiredItem            []string `bns:"enhance-required-item;repeat:4;max:0" json:"enhance-required-item" xml:"enhance-required-item,attr"`
	EnhanceRequiredItemCount       []int16 `bns:"enhance-required-item-count;repeat:4;min:-32768;max:32767;default:1" json:"enhance-required-item-count" xml:"enhance-required-item-count,attr"`
	EnhanceResetEnable             bool `bns:"enhance-reset-enable;max:0;default:n" json:"enhance-reset-enable" xml:"enhance-reset-enable,attr"`
	EnhanceResetMoney              int32 `bns:"enhance-reset-money;default:0" json:"enhance-reset-money" xml:"enhance-reset-money,attr"`
	EnhanceResetRequiredItem       []string `bns:"enhance-reset-required-item;repeat:4;max:0" json:"enhance-reset-required-item" xml:"enhance-reset-required-item,attr"`
	EnhanceResetRequiredItemCount  []int16 `bns:"enhance-reset-required-item-count;repeat:4;min:-32768;max:32767;default:1" json:"enhance-reset-required-item-count" xml:"enhance-reset-required-item-count,attr"`
}

// 指定表名
func (RelicEnhanceCost) TableName() string {
	return "RelicEnhanceCostData.xml"
}

// 指定版本
func (RelicEnhanceCost) TableVersion() string {
	return "1.0"
}

