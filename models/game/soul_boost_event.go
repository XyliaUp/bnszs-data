package game

import (
	"bnszs-data/models"
)

// SoulBoostEvent 模型
type SoulBoostEvent struct {
	models.Record
	Id                               int32 `bns:"id;key:true;required:true;min:1" json:"id" xml:"id,attr"`
	Alias                            string `bns:"alias;required:true;max:70" json:"alias" xml:"alias,attr"`
	EventNameText                    string `bns:"event-name-text;max:0" json:"event-name-text" xml:"event-name-text,attr"`
	EventName                        string `bns:"event-name;max:32" json:"event-name" xml:"event-name,attr"`
	EventNameEn                      string `bns:"event-name-en;max:32" json:"event-name-en" xml:"event-name-en,attr"`
	EventNameFr                      string `bns:"event-name-fr;max:32" json:"event-name-fr" xml:"event-name-fr,attr"`
	EventNameDe                      string `bns:"event-name-de;max:32" json:"event-name-de" xml:"event-name-de,attr"`
	EventNamePt                      string `bns:"event-name-pt;max:32" json:"event-name-pt" xml:"event-name-pt,attr"`
	EventNameTh                      string `bns:"event-name-th;max:32" json:"event-name-th" xml:"event-name-th,attr"`
	EventNameVn                      string `bns:"event-name-vn;max:32" json:"event-name-vn" xml:"event-name-vn,attr"`
	MissionStepNameType              SoulBoostEventMissionStepNameType `bns:"mission-step-name-type;max:0;default:none" json:"mission-step-name-type" xml:"mission-step-name-type,attr"`
	FrontImageset                    string `bns:"front-imageset;max:256" json:"front-imageset" xml:"front-imageset,attr"`
	BackImageset                     string `bns:"back-imageset;max:256" json:"back-imageset" xml:"back-imageset,attr"`
	FootImageset                     string `bns:"foot-imageset;max:256" json:"foot-imageset" xml:"foot-imageset,attr"`
	SlotImageset                     string `bns:"slot-imageset;max:256" json:"slot-imageset" xml:"slot-imageset,attr"`
	MaxPoint                         int32 `bns:"max-point;min:1;max:2000000000;default:1" json:"max-point" xml:"max-point,attr"`
	MaxItemPoint                     int32 `bns:"max-item-point;max:100000000;default:0" json:"max-item-point" xml:"max-item-point,attr"`
	GradePoint                       []int32 `bns:"grade-point;repeat:100;max:10000000;default:0" json:"grade-point" xml:"grade-point,attr"`
	GradeReward                      []string `bns:"grade-reward;repeat:100;max:0" json:"grade-reward" xml:"grade-reward,attr"`
	BmGradeReward                    []string `bns:"bm-grade-reward;repeat:100;max:0" json:"bm-grade-reward" xml:"bm-grade-reward,attr"`
	ExchangeRewardPoint              int32 `bns:"exchange-reward-point;max:10000000;default:0" json:"exchange-reward-point" xml:"exchange-reward-point,attr"`
	ExchangeRewardItem               string `bns:"exchange-reward-item;max:0" json:"exchange-reward-item" xml:"exchange-reward-item,attr"`
	ExchangeRewardItemCount          int16 `bns:"exchange-reward-item-count;min:1;max:32767;default:1" json:"exchange-reward-item-count" xml:"exchange-reward-item-count,attr"`
	ExchangeRewardContribution       int32 `bns:"exchange-reward-contribution;max:10000000;default:0" json:"exchange-reward-contribution" xml:"exchange-reward-contribution,attr"`
	BmExchangeRewardPoint            int32 `bns:"bm-exchange-reward-point;max:10000000;default:0" json:"bm-exchange-reward-point" xml:"bm-exchange-reward-point,attr"`
	BmExchangeRewardItem             string `bns:"bm-exchange-reward-item;max:0" json:"bm-exchange-reward-item" xml:"bm-exchange-reward-item,attr"`
	BmExchangeRewardItemCount        int16 `bns:"bm-exchange-reward-item-count;min:1;max:32767;default:1" json:"bm-exchange-reward-item-count" xml:"bm-exchange-reward-item-count,attr"`
	BmExchangeRewardContribution     int32 `bns:"bm-exchange-reward-contribution;max:10000000;default:0" json:"bm-exchange-reward-contribution" xml:"bm-exchange-reward-contribution,attr"`
	BmAccumulateRewardIntervalDay    int8 `bns:"bm-accumulate-reward-interval-day;max:127;default:0" json:"bm-accumulate-reward-interval-day" xml:"bm-accumulate-reward-interval-day,attr"`
	BmAccumulateRewardItem           string `bns:"bm-accumulate-reward-item;max:0" json:"bm-accumulate-reward-item" xml:"bm-accumulate-reward-item,attr"`
	BmAccumulateRewardItemCount      int16 `bns:"bm-accumulate-reward-item-count;min:1;max:32767;default:1" json:"bm-accumulate-reward-item-count" xml:"bm-accumulate-reward-item-count,attr"`
	BmAccumulateRewardStartTimeType  SoulBoostEventBmAccumulateRewardStartTimeType `bns:"bm-accumulate-reward-start-time-type;max:0;default:season-start-time" json:"bm-accumulate-reward-start-time-type" xml:"bm-accumulate-reward-start-time-type,attr"`
	BmActivateItem                   string `bns:"bm-activate-item;max:0" json:"bm-activate-item" xml:"bm-activate-item,attr"`
	BmActivateItemCount              int16 `bns:"bm-activate-item-count;min:1;max:32767;default:1" json:"bm-activate-item-count" xml:"bm-activate-item-count,attr"`
	UnlocatedStoreType               SoulBoostEventUnlocatedStoreType `bns:"unlocated-store-type;max:0;default:unlocated-none" json:"unlocated-store-type" xml:"unlocated-store-type,attr"`
	MissionStep                      []string `bns:"mission-step;repeat:40;max:0" json:"mission-step" xml:"mission-step,attr"`
	CoreRewardItem                   []string `bns:"core-reward-item;repeat:10;max:0" json:"core-reward-item" xml:"core-reward-item,attr"`
	PurchaseGrade                    bool `bns:"purchase-grade;max:0;default:n" json:"purchase-grade" xml:"purchase-grade,attr"`
}

// 指定表名
func (SoulBoostEvent) TableName() string {
	return "SoulBoostEventData.xml"
}

// 指定版本
func (SoulBoostEvent) TableVersion() string {
	return "8.1"
}


// SoulBoostEventMissionStepNameType 枚举类型定义
type SoulBoostEventMissionStepNameType string

const (
	SoulBoostEventMissionStepNameType_NONE SoulBoostEventMissionStepNameType = "none"
	SoulBoostEventMissionStepNameType_TYPE_1 SoulBoostEventMissionStepNameType = "type-1"
	SoulBoostEventMissionStepNameType_TYPE_2 SoulBoostEventMissionStepNameType = "type-2"
	SoulBoostEventMissionStepNameType_TYPE_3 SoulBoostEventMissionStepNameType = "type-3"
	SoulBoostEventMissionStepNameType_TYPE_4 SoulBoostEventMissionStepNameType = "type-4"
	SoulBoostEventMissionStepNameType_TYPE_5 SoulBoostEventMissionStepNameType = "type-5"
	SoulBoostEventMissionStepNameType_TYPE_6 SoulBoostEventMissionStepNameType = "type-6"
	SoulBoostEventMissionStepNameType_TYPE_7 SoulBoostEventMissionStepNameType = "type-7"
	SoulBoostEventMissionStepNameType_TYPE_8 SoulBoostEventMissionStepNameType = "type-8"
)

func (t *SoulBoostEventMissionStepNameType) UnmarshalText(text []byte) error {
	*t = SoulBoostEventMissionStepNameType(string(text))
	return nil
}


// SoulBoostEventBmAccumulateRewardStartTimeType 枚举类型定义
type SoulBoostEventBmAccumulateRewardStartTimeType string

const (
	SoulBoostEventBmAccumulateRewardStartTimeType_NONE SoulBoostEventBmAccumulateRewardStartTimeType = "none"
	SoulBoostEventBmAccumulateRewardStartTimeType_SEASON_START_TIME SoulBoostEventBmAccumulateRewardStartTimeType = "season-start-time"
	SoulBoostEventBmAccumulateRewardStartTimeType_PARTICIPATION_TIME SoulBoostEventBmAccumulateRewardStartTimeType = "participation-time"
)

func (t *SoulBoostEventBmAccumulateRewardStartTimeType) UnmarshalText(text []byte) error {
	*t = SoulBoostEventBmAccumulateRewardStartTimeType(string(text))
	return nil
}


// SoulBoostEventUnlocatedStoreType 枚举类型定义
type SoulBoostEventUnlocatedStoreType string

const (
	SoulBoostEventUnlocatedStoreType_UNLOCATED_NONE SoulBoostEventUnlocatedStoreType = "unlocated-none"
	SoulBoostEventUnlocatedStoreType_UNLOCATED_STORE SoulBoostEventUnlocatedStoreType = "unlocated-store"
	SoulBoostEventUnlocatedStoreType_ACCOUNT_STORE SoulBoostEventUnlocatedStoreType = "account-store"
	SoulBoostEventUnlocatedStoreType_SOUL_BOOST_STORE_1 SoulBoostEventUnlocatedStoreType = "soul-boost-store-1"
	SoulBoostEventUnlocatedStoreType_SOUL_BOOST_STORE_2 SoulBoostEventUnlocatedStoreType = "soul-boost-store-2"
	SoulBoostEventUnlocatedStoreType_SOUL_BOOST_STORE_3 SoulBoostEventUnlocatedStoreType = "soul-boost-store-3"
	SoulBoostEventUnlocatedStoreType_SOUL_BOOST_STORE_4 SoulBoostEventUnlocatedStoreType = "soul-boost-store-4"
	SoulBoostEventUnlocatedStoreType_SOUL_BOOST_STORE_5 SoulBoostEventUnlocatedStoreType = "soul-boost-store-5"
	SoulBoostEventUnlocatedStoreType_SOUL_BOOST_STORE_6 SoulBoostEventUnlocatedStoreType = "soul-boost-store-6"
	SoulBoostEventUnlocatedStoreType_EVENT_STORE SoulBoostEventUnlocatedStoreType = "event-store"
)

func (t *SoulBoostEventUnlocatedStoreType) UnmarshalText(text []byte) error {
	*t = SoulBoostEventUnlocatedStoreType(string(text))
	return nil
}

