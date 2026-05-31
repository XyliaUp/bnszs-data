package game

import (
	"bnszs-data/models"
)

// WaveDungeonReward 模型
type WaveDungeonReward struct {
	models.Record
	Id               int16 `bns:"id;key:true;required:true;min:1;max:32767" json:"id" xml:"id,attr"`
	DifficultyType   WaveDungeonRewardDifficultyType `bns:"difficulty-type;key:true;required:true;max:0" json:"difficulty-type" xml:"difficulty-type,attr"`
	Wave             int8 `bns:"wave;key:true;required:true;min:1;max:127" json:"wave" xml:"wave,attr"`
	RewardExp        int32 `bns:"reward-exp;default:0" json:"reward-exp" xml:"reward-exp,attr"`
	RewardMoney      int32 `bns:"reward-money;default:0" json:"reward-money" xml:"reward-money,attr"`
	RewardItem       string `bns:"reward-item;max:0" json:"reward-item" xml:"reward-item,attr"`
	RewardItemCount  int16 `bns:"reward-item-count;max:32767;default:0" json:"reward-item-count" xml:"reward-item-count,attr"`
}

// 指定表名
func (WaveDungeonReward) TableName() string {
	return "WaveDungeonRewardData.xml"
}

// 指定版本
func (WaveDungeonReward) TableVersion() string {
	return "2.0"
}


// WaveDungeonRewardDifficultyType 枚举类型定义
type WaveDungeonRewardDifficultyType string

const (
	WaveDungeonRewardDifficultyType_NONE WaveDungeonRewardDifficultyType = "none"
	WaveDungeonRewardDifficultyType_EASY WaveDungeonRewardDifficultyType = "easy"
	WaveDungeonRewardDifficultyType_NORMAL WaveDungeonRewardDifficultyType = "normal"
	WaveDungeonRewardDifficultyType_HARD WaveDungeonRewardDifficultyType = "hard"
)

func (t *WaveDungeonRewardDifficultyType) UnmarshalText(text []byte) error {
	*t = WaveDungeonRewardDifficultyType(string(text))
	return nil
}

