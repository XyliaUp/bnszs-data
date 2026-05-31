package game

import (
	"bnszs-data/models"
)

// BoardGachaReward 模型
type BoardGachaReward struct {
	models.Record
	RewardType                BoardGachaRewardRewardType `bns:"reward-type;required:true;max:0" json:"reward-type" xml:"reward-type,attr"`
	RankMin                   int16 `bns:"rank-min;max:32767;default:0" json:"rank-min" xml:"rank-min,attr"`
	RankMax                   int16 `bns:"rank-max;max:32767;default:0" json:"rank-max" xml:"rank-max,attr"`
	ParticipationCount        int16 `bns:"participation-count;max:32767;default:0" json:"participation-count" xml:"participation-count,attr"`
	RewardItem                string `bns:"reward-item;max:0" json:"reward-item" xml:"reward-item,attr"`
	RewardItemCount           int16 `bns:"reward-item-count;min:-32768;max:32767;default:0" json:"reward-item-count" xml:"reward-item-count,attr"`
	LuckyRewardItem           []string `bns:"lucky-reward-item;repeat:5;max:0" json:"lucky-reward-item" xml:"lucky-reward-item,attr"`
	LuckyRewardItemCount      []int16 `bns:"lucky-reward-item-count;repeat:5;min:-32768;max:32767;default:0" json:"lucky-reward-item-count" xml:"lucky-reward-item-count,attr"`
	LuckyRewardRepresentItem  string `bns:"lucky-reward-represent-item;max:0" json:"lucky-reward-represent-item" xml:"lucky-reward-represent-item,attr"`
}

// 指定表名
func (BoardGachaReward) TableName() string {
	return "BoardGachaRewardData.xml"
}

// 指定版本
func (BoardGachaReward) TableVersion() string {
	return "0.1"
}


// BoardGachaRewardRewardType 枚举类型定义
type BoardGachaRewardRewardType string

const (
	BoardGachaRewardRewardType_NONE BoardGachaRewardRewardType = "none"
	BoardGachaRewardRewardType_RANK BoardGachaRewardRewardType = "rank"
	BoardGachaRewardRewardType_LINE BoardGachaRewardRewardType = "line"
	BoardGachaRewardRewardType_LUCKY BoardGachaRewardRewardType = "lucky"
	BoardGachaRewardRewardType_PARTICIPATION BoardGachaRewardRewardType = "participation"
)

func (t *BoardGachaRewardRewardType) UnmarshalText(text []byte) error {
	*t = BoardGachaRewardRewardType(string(text))
	return nil
}

