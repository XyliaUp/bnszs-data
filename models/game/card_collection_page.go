package game

import (
	"bnszs-data/models"
)

// CardCollectionPage 模型
type CardCollectionPage struct {
	models.Record
	Page           int8 `bns:"page;key:true;required:true;min:1;max:10" json:"page" xml:"page,attr"`
	Name           string `bns:"name;max:0" json:"name" xml:"name,attr"`
	CostMoney      int32 `bns:"cost-money;default:0" json:"cost-money" xml:"cost-money,attr"`
	CostItem       []string `bns:"cost-item;repeat:4;max:0" json:"cost-item" xml:"cost-item,attr"`
	CostItemCount  []int16 `bns:"cost-item-count;repeat:4;max:30000;default:0" json:"cost-item-count" xml:"cost-item-count,attr"`
}

// 指定表名
func (CardCollectionPage) TableName() string {
	return "CardCollectionPageData.xml"
}

// 指定版本
func (CardCollectionPage) TableVersion() string {
	return "1.0"
}

