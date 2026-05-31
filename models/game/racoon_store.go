package game

import (
	"bnszs-data/models"
)

// RacoonStore 模型
type RacoonStore struct {
	models.Record
	Id                   int32 `bns:"id;key:true;required:true;min:1" json:"id" xml:"id,attr"`
	Alias                string `bns:"alias;required:true;max:70" json:"alias" xml:"alias,attr"`
	StoreTabSortNo       int8 `bns:"store-tab-sort-no;required:true;min:-128;max:127" json:"store-tab-sort-no" xml:"store-tab-sort-no,attr"`
	StoreTabName         string `bns:"store-tab-name;max:0" json:"store-tab-name" xml:"store-tab-name,attr"`
	StartDate            string `bns:"start-date;required:true;max:0" json:"start-date" xml:"start-date,attr"`
	EndDate              string `bns:"end-date;required:true;max:0" json:"end-date" xml:"end-date,attr"`
	IsRetire             bool `bns:"is-retire;max:0;default:n" json:"is-retire" xml:"is-retire,attr"`
	SlotGroup            []int32 `bns:"slot-group;required:true;repeat:8;min:-2147483647" json:"slot-group" xml:"slot-group,attr"`
	FreeResetAmount      int8 `bns:"free-reset-amount;max:125;default:0" json:"free-reset-amount" xml:"free-reset-amount,attr"`
	PaidResetAmount      int8 `bns:"paid-reset-amount;max:125;default:0" json:"paid-reset-amount" xml:"paid-reset-amount,attr"`
	PaidResetCostType    RacoonStorePaidResetCostType `bns:"paid-reset-cost-type;required:true;max:0" json:"paid-reset-cost-type" xml:"paid-reset-cost-type,attr"`
	PaidResetCostItem    string `bns:"paid-reset-cost-item;max:0" json:"paid-reset-cost-item" xml:"paid-reset-cost-item,attr"`
	PaidResetCostAmount  int64 `bns:"paid-reset-cost-amount;required:true;min:-9223372036854775807;max:9223372036854775807" json:"paid-reset-cost-amount" xml:"paid-reset-cost-amount,attr"`
	AutoResetTime        string `bns:"auto-reset-time;required:true;max:0" json:"auto-reset-time" xml:"auto-reset-time,attr"`
}

// 指定表名
func (RacoonStore) TableName() string {
	return "RacoonStoreData.xml"
}

// 指定版本
func (RacoonStore) TableVersion() string {
	return "2.0"
}


// RacoonStorePaidResetCostType 枚举类型定义
type RacoonStorePaidResetCostType string

const (
	RacoonStorePaidResetCostType_NONE RacoonStorePaidResetCostType = "none"
	RacoonStorePaidResetCostType_ITEM RacoonStorePaidResetCostType = "item"
	RacoonStorePaidResetCostType_STONE RacoonStorePaidResetCostType = "stone"
	RacoonStorePaidResetCostType_RED_STONE RacoonStorePaidResetCostType = "red-stone"
	RacoonStorePaidResetCostType_MONEY RacoonStorePaidResetCostType = "money"
)

func (t *RacoonStorePaidResetCostType) UnmarshalText(text []byte) error {
	*t = RacoonStorePaidResetCostType(string(text))
	return nil
}

