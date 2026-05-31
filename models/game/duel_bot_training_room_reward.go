package game

import (
	"bnszs-data/models"
)

// DuelBotTrainingRoomReward 模型
type DuelBotTrainingRoomReward struct {
	models.Record
	Job              models.JobSeq `bns:"job;key:true;required:true;min:1;max:9" json:"job" xml:"job,attr"`
	Grade            int16 `bns:"grade;key:true;required:true;min:1;max:10" json:"grade" xml:"grade,attr"`
	Achievement      int8 `bns:"achievement;key:true;required:true;min:1;max:3" json:"achievement" xml:"achievement,attr"`
	RewardItem       []string `bns:"reward-item;repeat:3;max:0" json:"reward-item" xml:"reward-item,attr"`
	RewardItemCount  []int8 `bns:"reward-item-count;repeat:3;max:101;default:0" json:"reward-item-count" xml:"reward-item-count,attr"`
	RewardExp        int32 `bns:"reward-exp;max:100001;default:0" json:"reward-exp" xml:"reward-exp,attr"`
}

// 指定表名
func (DuelBotTrainingRoomReward) TableName() string {
	return "DuelBotTrainingRoomRewardData.xml"
}

// 指定版本
func (DuelBotTrainingRoomReward) TableVersion() string {
	return "0.4"
}

