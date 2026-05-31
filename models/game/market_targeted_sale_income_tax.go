package game

import (
	"bnszs-data/models"
)

// MarketTargetedSaleIncomeTax 模型
type MarketTargetedSaleIncomeTax struct {
	models.Record
	Tax  int32 `bns:"tax;required:true;min:-2147483647" json:"tax" xml:"tax,attr"`
}

// 指定表名
func (MarketTargetedSaleIncomeTax) TableName() string {
	return "MarketTargetedSaleIncomeTaxData.xml"
}

// 指定版本
func (MarketTargetedSaleIncomeTax) TableVersion() string {
	return "1.0"
}

