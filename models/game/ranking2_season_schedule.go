package game

import (
	"bnszs-data/models"
)

// Ranking2SeasonSchedule 模型
type Ranking2SeasonSchedule struct {
	models.Record
	Id                    int32 `bns:"id;key:true;required:true;min:1" json:"id" xml:"id,attr"`
	Alias                 string `bns:"alias;required:true;max:70" json:"alias" xml:"alias,attr"`
	Season                string `bns:"season;max:0" json:"season" xml:"season,attr"`
	ScheduleNumber        int8 `bns:"schedule-number;min:1;max:20;default:0" json:"schedule-number" xml:"schedule-number,attr"`
	StartTime             string `bns:"start-time;max:0" json:"start-time" xml:"start-time,attr"`
	EndTime               string `bns:"end-time;max:0" json:"end-time" xml:"end-time,attr"`
	RewardGroup           string `bns:"reward-group;max:0" json:"reward-group" xml:"reward-group,attr"`
	IsJoinReward          bool `bns:"is-join-reward;max:0;default:n" json:"is-join-reward" xml:"is-join-reward,attr"`
	IsJobReward           bool `bns:"is-job-reward;max:0;default:n" json:"is-job-reward" xml:"is-job-reward,attr"`
	LuckyRewardCount      int32 `bns:"lucky-reward-count;min:-2147483647;default:0" json:"lucky-reward-count" xml:"lucky-reward-count,attr"`
	RequireTier           int8 `bns:"require-tier;max:20;default:0" json:"require-tier" xml:"require-tier,attr"`
	LuckyTaxRewardRate    int16 `bns:"lucky-tax-reward-rate;max:10000;default:0" json:"lucky-tax-reward-rate" xml:"lucky-tax-reward-rate,attr"`
	ShowAccumurateReward  bool `bns:"show-accumurate-reward;max:0;default:n" json:"show-accumurate-reward" xml:"show-accumurate-reward,attr"`
}

// 指定表名
func (Ranking2SeasonSchedule) TableName() string {
	return "Ranking2SeasonScheduleData.xml"
}

// 指定版本
func (Ranking2SeasonSchedule) TableVersion() string {
	return "6.0"
}

