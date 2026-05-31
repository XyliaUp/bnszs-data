package game

import (
	"bnszs-data/models"
)

// MarketRegisterAmountTaxRate 模型
type MarketRegisterAmountTaxRate struct {
	models.Record
	MinAmount  int16 `bns:"min-amount;required:true;min:1;max:10000" json:"min-amount" xml:"min-amount,attr"`
	MaxAmount  int16 `bns:"max-amount;required:true;min:1;max:10000" json:"max-amount" xml:"max-amount,attr"`
	TaxRate    int16 `bns:"tax-rate;required:true;min:-32768;max:32767" json:"tax-rate" xml:"tax-rate,attr"`
}

// 指定表名
func (MarketRegisterAmountTaxRate) TableName() string {
	return "MarketRegisterAmountTaxRateData.xml"
}

// 指定版本
func (MarketRegisterAmountTaxRate) TableVersion() string {
	return "0.2"
}

