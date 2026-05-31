package game

import (
	"bnszs-data/models"
)

// HyperRacingGame 模型
type HyperRacingGame struct {
	models.Record
	Alias           string `bns:"alias;required:true;max:70" json:"alias" xml:"alias,attr"`
	Zone            string `bns:"zone;required:true;max:0" json:"zone" xml:"zone,attr"`
	Id              int32 `bns:"id;key:true;required:true;min:1" json:"id" xml:"id,attr"`
	PlayTime        string `bns:"play-time;default:0" json:"play-time" xml:"play-time,attr"`
	Group           string `bns:"group;max:0" json:"group" xml:"group,attr"`
	PublicRaid      string `bns:"public-raid;required:true;max:0" json:"public-raid" xml:"public-raid,attr"`
	Reward          []string `bns:"reward;repeat:4;max:0" json:"reward" xml:"reward,attr"`
	RewardTime      []string `bns:"reward-time;repeat:4;default:0" json:"reward-time" xml:"reward-time,attr"`
	FinishReward    string `bns:"finish-reward;max:0" json:"finish-reward" xml:"finish-reward,attr"`
	TimeoutReward   string `bns:"timeout-reward;max:0" json:"timeout-reward" xml:"timeout-reward,attr"`
	GoalFootSwitch  string `bns:"goal-foot-switch;max:0" json:"goal-foot-switch" xml:"goal-foot-switch,attr"`
}

// 指定表名
func (HyperRacingGame) TableName() string {
	return "HyperRacingGameData.xml"
}

// 指定版本
func (HyperRacingGame) TableVersion() string {
	return "2.0"
}

