package game

import (
	"bnszs-data/models"
)

// RandomStoreItem 模型
type RandomStoreItem struct {
	models.Record
	Id                   int16 `bns:"id;key:true;required:true;min:1;max:30000" json:"id" xml:"id,attr"`
	Alias                string `bns:"alias;required:true;max:70" json:"alias" xml:"alias,attr"`
	Item                 string `bns:"item;required:true;max:0" json:"item" xml:"item,attr"`
	ItemCount            int16 `bns:"item-count;min:1;max:1000;default:1" json:"item-count" xml:"item-count,attr"`
	ItemPriceMoney       int32 `bns:"item-price-money;max:1000000000;default:0" json:"item-price-money" xml:"item-price-money,attr"`
	ItemPriceItem        string `bns:"item-price-item;max:0" json:"item-price-item" xml:"item-price-item,attr"`
	ItemPriceItemAmount  int16 `bns:"item-price-item-amount;max:1000;default:0" json:"item-price-item-amount" xml:"item-price-item-amount,attr"`
}

// 指定表名
func (RandomStoreItem) TableName() string {
	return "RandomStoreItemData.xml"
}

// 指定版本
func (RandomStoreItem) TableVersion() string {
	return "0.2"
}

