package game

import (
	"bnszs-data/models"
)

// ExpandRandomStore 模型
type ExpandRandomStore struct {
	models.Record
	RandomStoreNumber              ExpandRandomStoreRandomStoreNumber `bns:"random-store-number;key:true;required:true;max:0" json:"random-store-number" xml:"random-store-number,attr"`
	SlotIndex                      int8 `bns:"slot-index;key:true;required:true;min:3;max:8" json:"slot-index" xml:"slot-index,attr"`
	RequiredItem                   string `bns:"required-item;required:true;max:0" json:"required-item" xml:"required-item,attr"`
	RequiredItemCount              int8 `bns:"required-item-count;min:1;max:100;default:1" json:"required-item-count" xml:"required-item-count,attr"`
	RequiredItemForInstantPayment  string `bns:"required-item-for-instant-payment;max:0" json:"required-item-for-instant-payment" xml:"required-item-for-instant-payment,attr"`
}

// 指定表名
func (ExpandRandomStore) TableName() string {
	return "ExpandRandomStoreData.xml"
}

// 指定版本
func (ExpandRandomStore) TableVersion() string {
	return "0.3"
}


// ExpandRandomStoreRandomStoreNumber 枚举类型定义
type ExpandRandomStoreRandomStoreNumber string

const (
	ExpandRandomStoreRandomStoreNumber_INVALID_NUMBER ExpandRandomStoreRandomStoreNumber = "invalid-number"
	ExpandRandomStoreRandomStoreNumber_RANDOM_STORE_1 ExpandRandomStoreRandomStoreNumber = "random-store-1"
	ExpandRandomStoreRandomStoreNumber_RANDOM_STORE_2 ExpandRandomStoreRandomStoreNumber = "random-store-2"
)

func (t *ExpandRandomStoreRandomStoreNumber) UnmarshalText(text []byte) error {
	*t = ExpandRandomStoreRandomStoreNumber(string(text))
	return nil
}

