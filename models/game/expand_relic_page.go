package game

import (
	"bnszs-data/models"
)

// ExpandRelicPage 模型
type ExpandRelicPage struct {
	models.Record
	PageNumber         int8 `bns:"page-number;key:true;required:true;min:1;max:10" json:"page-number" xml:"page-number,attr"`
	Money              int32 `bns:"money;default:0" json:"money" xml:"money,attr"`
	RequiredItem       []string `bns:"required-item;repeat:4;max:0" json:"required-item" xml:"required-item,attr"`
	RequiredItemCount  []int32 `bns:"required-item-count;repeat:4;min:-2147483647;default:1" json:"required-item-count" xml:"required-item-count,attr"`
}

// 指定表名
func (ExpandRelicPage) TableName() string {
	return "ExpandRelicPageData.xml"
}

// 指定版本
func (ExpandRelicPage) TableVersion() string {
	return "1.0"
}

