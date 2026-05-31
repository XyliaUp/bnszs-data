package game

import (
	"bnszs-data/models"
)

// StoreByItem 模型
type StoreByItem struct {
	models.Record
	Id                int64 `bns:"id;key:true;required:true;min:-9223372036854775807;max:9223372036854775807" json:"id" xml:"id,attr"`
	Alias             string `bns:"alias;required:true;max:70" json:"alias" xml:"alias,attr"`
	AcquireItem       []string `bns:"acquire-item;repeat:100;max:0" json:"acquire-item" xml:"acquire-item,attr"`
	DisposeItem       []string `bns:"dispose-item;repeat:100;max:0" json:"dispose-item" xml:"dispose-item,attr"`
	DisposeItemCount  []int16 `bns:"dispose-item-count;repeat:100;max:10000;default:0" json:"dispose-item-count" xml:"dispose-item-count,attr"`
}

// 指定表名
func (StoreByItem) TableName() string {
	return "StoreByItemData.xml"
}

// 指定版本
func (StoreByItem) TableVersion() string {
	return "0.4"
}

