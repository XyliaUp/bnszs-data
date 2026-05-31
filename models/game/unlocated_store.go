package game

import (
	"bnszs-data/models"
)

// UnlocatedStore 模型
type UnlocatedStore struct {
	models.Record
	Id                             int32 `bns:"id;key:true;required:true;min:1" json:"id" xml:"id,attr"`
	Alias                          string `bns:"alias;required:true;max:70" json:"alias" xml:"alias,attr"`
	Publisher                      UnlocatedStorePublisher `bns:"publisher;max:0;default:none" json:"publisher" xml:"publisher,attr"`
	Store2                         string `bns:"store2;required:true;max:0" json:"store2" xml:"store2,attr"`
	AvailableOnlyWithGradeBenefit  bool `bns:"available-only-with-grade-benefit;max:0;default:n" json:"available-only-with-grade-benefit" xml:"available-only-with-grade-benefit,attr"`
	UnlocatedStoreType             UnlocatedStoreUnlocatedStoreType `bns:"unlocated-store-type;required:true;max:0;default:unlocated-store" json:"unlocated-store-type" xml:"unlocated-store-type,attr"`
}

// 指定表名
func (UnlocatedStore) TableName() string {
	return "UnlocatedStoreData.xml"
}

// 指定版本
func (UnlocatedStore) TableVersion() string {
	return "2.0"
}


// UnlocatedStorePublisher 枚举类型定义
type UnlocatedStorePublisher string

const (
	UnlocatedStorePublisher_NONE UnlocatedStorePublisher = "NONE"
	UnlocatedStorePublisher_NCK UnlocatedStorePublisher = "NCK"
	UnlocatedStorePublisher_NCA UnlocatedStorePublisher = "NCA"
	UnlocatedStorePublisher_NCJ UnlocatedStorePublisher = "NCJ"
	UnlocatedStorePublisher_NCT UnlocatedStorePublisher = "NCT"
	UnlocatedStorePublisher_INV UnlocatedStorePublisher = "INV"
	UnlocatedStorePublisher_TX UnlocatedStorePublisher = "TX"
	UnlocatedStorePublisher_NCK_NEO_GOLD UnlocatedStorePublisher = "NCK_NEO_GOLD"
)

func (t *UnlocatedStorePublisher) UnmarshalText(text []byte) error {
	*t = UnlocatedStorePublisher(string(text))
	return nil
}


// UnlocatedStoreUnlocatedStoreType 枚举类型定义
type UnlocatedStoreUnlocatedStoreType string

const (
	UnlocatedStoreUnlocatedStoreType_UNLOCATED_NONE UnlocatedStoreUnlocatedStoreType = "unlocated-none"
	UnlocatedStoreUnlocatedStoreType_UNLOCATED_STORE UnlocatedStoreUnlocatedStoreType = "unlocated-store"
	UnlocatedStoreUnlocatedStoreType_ACCOUNT_STORE UnlocatedStoreUnlocatedStoreType = "account-store"
	UnlocatedStoreUnlocatedStoreType_SOUL_BOOST_STORE_1 UnlocatedStoreUnlocatedStoreType = "soul-boost-store-1"
	UnlocatedStoreUnlocatedStoreType_SOUL_BOOST_STORE_2 UnlocatedStoreUnlocatedStoreType = "soul-boost-store-2"
	UnlocatedStoreUnlocatedStoreType_SOUL_BOOST_STORE_3 UnlocatedStoreUnlocatedStoreType = "soul-boost-store-3"
	UnlocatedStoreUnlocatedStoreType_SOUL_BOOST_STORE_4 UnlocatedStoreUnlocatedStoreType = "soul-boost-store-4"
	UnlocatedStoreUnlocatedStoreType_SOUL_BOOST_STORE_5 UnlocatedStoreUnlocatedStoreType = "soul-boost-store-5"
	UnlocatedStoreUnlocatedStoreType_SOUL_BOOST_STORE_6 UnlocatedStoreUnlocatedStoreType = "soul-boost-store-6"
	UnlocatedStoreUnlocatedStoreType_EVENT_STORE UnlocatedStoreUnlocatedStoreType = "event-store"
)

func (t *UnlocatedStoreUnlocatedStoreType) UnmarshalText(text []byte) error {
	*t = UnlocatedStoreUnlocatedStoreType(string(text))
	return nil
}

