package game

import (
	"bnszs-data/models"
)

// MarketSaleIncomeTaxRate 模型
type MarketSaleIncomeTaxRate struct {
	models.Record
	PriceType  int8 `bns:"price-type;required:true;min:-128;max:127" json:"price-type" xml:"price-type,attr"`
	Interval   int64 `bns:"interval;required:true;min:-9223372036854775807;max:9223372036854775807" json:"interval" xml:"interval,attr"`
	TaxRate    int32 `bns:"tax-rate;required:true;min:-2147483647" json:"tax-rate" xml:"tax-rate,attr"`
}

// 指定表名
func (MarketSaleIncomeTaxRate) TableName() string {
	return "MarketSaleIncomeTaxRateData.xml"
}

// 指定版本
func (MarketSaleIncomeTaxRate) TableVersion() string {
	return "2.0"
}

