package game

import (
	"bnszs-data/models"
)

// UnlocatedStoreUi 模型
type UnlocatedStoreUi struct {
	models.Record
	UnlocatedStoreType  UnlocatedStoreUiUnlocatedStoreType `bns:"unlocated-store-type;key:true;required:true;max:0" json:"unlocated-store-type" xml:"unlocated-store-type,attr"`
	TitleIcon           string `bns:"title-icon;required:true;max:50" json:"title-icon" xml:"title-icon,attr"`
	TitleText           string `bns:"title-text;required:true;max:0" json:"title-text" xml:"title-text,attr"`
	ButtonIcon          string `bns:"button-icon;max:50" json:"button-icon" xml:"button-icon,attr"`
	ButtonText          string `bns:"button-text;max:0" json:"button-text" xml:"button-text,attr"`
}

// 指定表名
func (UnlocatedStoreUi) TableName() string {
	return "UnlocatedStoreUiData.xml"
}

// 指定版本
func (UnlocatedStoreUi) TableVersion() string {
	return "0.1"
}


// UnlocatedStoreUiUnlocatedStoreType 枚举类型定义
type UnlocatedStoreUiUnlocatedStoreType string

const (
	UnlocatedStoreUiUnlocatedStoreType_UNLOCATED_NONE UnlocatedStoreUiUnlocatedStoreType = "unlocated-none"
	UnlocatedStoreUiUnlocatedStoreType_UNLOCATED_STORE UnlocatedStoreUiUnlocatedStoreType = "unlocated-store"
	UnlocatedStoreUiUnlocatedStoreType_ACCOUNT_STORE UnlocatedStoreUiUnlocatedStoreType = "account-store"
	UnlocatedStoreUiUnlocatedStoreType_SOUL_BOOST_STORE_1 UnlocatedStoreUiUnlocatedStoreType = "soul-boost-store-1"
	UnlocatedStoreUiUnlocatedStoreType_SOUL_BOOST_STORE_2 UnlocatedStoreUiUnlocatedStoreType = "soul-boost-store-2"
	UnlocatedStoreUiUnlocatedStoreType_SOUL_BOOST_STORE_3 UnlocatedStoreUiUnlocatedStoreType = "soul-boost-store-3"
	UnlocatedStoreUiUnlocatedStoreType_SOUL_BOOST_STORE_4 UnlocatedStoreUiUnlocatedStoreType = "soul-boost-store-4"
	UnlocatedStoreUiUnlocatedStoreType_SOUL_BOOST_STORE_5 UnlocatedStoreUiUnlocatedStoreType = "soul-boost-store-5"
	UnlocatedStoreUiUnlocatedStoreType_SOUL_BOOST_STORE_6 UnlocatedStoreUiUnlocatedStoreType = "soul-boost-store-6"
	UnlocatedStoreUiUnlocatedStoreType_EVENT_STORE UnlocatedStoreUiUnlocatedStoreType = "event-store"
)

func (t *UnlocatedStoreUiUnlocatedStoreType) UnmarshalText(text []byte) error {
	*t = UnlocatedStoreUiUnlocatedStoreType(string(text))
	return nil
}

