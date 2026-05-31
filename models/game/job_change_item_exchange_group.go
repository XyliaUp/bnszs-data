package game

import (
	"bnszs-data/models"
)

// JobChangeItemExchangeGroup 模型
type JobChangeItemExchangeGroup struct {
	models.Record
	Id             int32 `bns:"id;key:true;required:true;min:1" json:"id" xml:"id,attr"`
	Alias          string `bns:"alias;required:true;max:70" json:"alias" xml:"alias,attr"`
	CostItem       string `bns:"cost-item;max:0" json:"cost-item" xml:"cost-item,attr"`
	CostItemCount  int16 `bns:"cost-item-count;min:1;max:32767;default:1" json:"cost-item-count" xml:"cost-item-count,attr"`
}

// 指定表名
func (JobChangeItemExchangeGroup) TableName() string {
	return "JobChangeItemExchangeGroupData.xml"
}

// 指定版本
func (JobChangeItemExchangeGroup) TableVersion() string {
	return "2.3"
}

