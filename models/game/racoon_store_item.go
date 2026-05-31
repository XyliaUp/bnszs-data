package game

import (
	"bnszs-data/models"
)

// RacoonStoreItem 模型
type RacoonStoreItem struct {
	models.Record
	Id              int32 `bns:"id;key:true;required:true;min:1" json:"id" xml:"id,attr"`
	Alias           string `bns:"alias;required:true;max:70" json:"alias" xml:"alias,attr"`
	SlotGroup       int32 `bns:"slot-group;required:true;min:-2147483647" json:"slot-group" xml:"slot-group,attr"`
	Item            string `bns:"item;required:true;max:0" json:"item" xml:"item,attr"`
	ItemCount       int16 `bns:"item-count;min:-32768;max:32767;default:0" json:"item-count" xml:"item-count,attr"`
	ItemGrade       RacoonStoreItemItemGrade `bns:"item-grade;max:0;default:good" json:"item-grade" xml:"item-grade,attr"`
	ItemProbWeight  int16 `bns:"item-prob-weight;required:true;min:1;max:10000" json:"item-prob-weight" xml:"item-prob-weight,attr"`
	ItemCost        int32 `bns:"item-cost;max:2100000000;default:0" json:"item-cost" xml:"item-cost,attr"`
	CostType        RacoonStoreItemCostType `bns:"cost-type;required:true;max:0" json:"cost-type" xml:"cost-type,attr"`
	CostItem        string `bns:"cost-item;max:0" json:"cost-item" xml:"cost-item,attr"`
}

// 指定表名
func (RacoonStoreItem) TableName() string {
	return "RacoonStoreItemData.xml"
}

// 指定版本
func (RacoonStoreItem) TableVersion() string {
	return "3.0"
}


// RacoonStoreItemItemGrade 枚举类型定义
type RacoonStoreItemItemGrade string

const (
	RacoonStoreItemItemGrade_NONE RacoonStoreItemItemGrade = "none"
	RacoonStoreItemItemGrade_GOOD RacoonStoreItemItemGrade = "good"
	RacoonStoreItemItemGrade_GREAT RacoonStoreItemItemGrade = "great"
	RacoonStoreItemItemGrade_BIG_GREAT RacoonStoreItemItemGrade = "big-great"
)

func (t *RacoonStoreItemItemGrade) UnmarshalText(text []byte) error {
	*t = RacoonStoreItemItemGrade(string(text))
	return nil
}


// RacoonStoreItemCostType 枚举类型定义
type RacoonStoreItemCostType string

const (
	RacoonStoreItemCostType_NONE RacoonStoreItemCostType = "none"
	RacoonStoreItemCostType_ITEM RacoonStoreItemCostType = "item"
	RacoonStoreItemCostType_STONE RacoonStoreItemCostType = "stone"
	RacoonStoreItemCostType_RED_STONE RacoonStoreItemCostType = "red-stone"
	RacoonStoreItemCostType_MONEY RacoonStoreItemCostType = "money"
)

func (t *RacoonStoreItemCostType) UnmarshalText(text []byte) error {
	*t = RacoonStoreItemCostType(string(text))
	return nil
}

