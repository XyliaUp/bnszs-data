package game

import (
	"bnszs-data/models"
)

// AttractionReward 模型
type AttractionReward struct {
	models.Record
	Alias               string `bns:"alias;required:true;max:70" json:"alias" xml:"alias,attr"`
	RewardContentsType  AttractionRewardRewardContentsType `bns:"reward-contents-type;key:true;required:true;max:0" json:"reward-contents-type" xml:"reward-contents-type,attr"`
	Id                  int16 `bns:"id;key:true;required:true;min:1;max:32767" json:"id" xml:"id,attr"`
	RewardItem          []string `bns:"reward-item;repeat:3;max:0" json:"reward-item" xml:"reward-item,attr"`
	RewardItemCount     []int8 `bns:"reward-item-count;repeat:3;min:-128;max:127;default:0" json:"reward-item-count" xml:"reward-item-count,attr"`
	RewardExp           int32 `bns:"reward-exp;max:2000000000;default:0" json:"reward-exp" xml:"reward-exp,attr"`
}

// 指定表名
func (AttractionReward) TableName() string {
	return "AttractionRewardData.xml"
}

// 指定版本
func (AttractionReward) TableVersion() string {
	return "0.3"
}


// AttractionRewardRewardContentsType 枚举类型定义
type AttractionRewardRewardContentsType string

const (
	AttractionRewardRewardContentsType_NONE AttractionRewardRewardContentsType = "none"
	AttractionRewardRewardContentsType_BATTLE_ROYAL_FIELD AttractionRewardRewardContentsType = "battle-royal-field"
	AttractionRewardRewardContentsType_BATTLE_ROYAL_FIELD_FOR_PARTY AttractionRewardRewardContentsType = "battle-royal-field-for-party"
)

func (t *AttractionRewardRewardContentsType) UnmarshalText(text []byte) error {
	*t = AttractionRewardRewardContentsType(string(text))
	return nil
}

