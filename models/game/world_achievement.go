package game

import (
	"bnszs-data/models"
)

// WorldAchievement 模型
type WorldAchievement struct {
	models.Record
	Id                   int32 `bns:"id;key:true;required:true;min:1" json:"id" xml:"id,attr"`
	Grade                int16 `bns:"grade;key:true;required:true;min:1;max:32767" json:"grade" xml:"grade,attr"`
	OpenDate             string `bns:"open-date;max:0" json:"open-date" xml:"open-date,attr"`
	RequireContribution  int32 `bns:"require-contribution;required:true;min:1" json:"require-contribution" xml:"require-contribution,attr"`
	RewardItem           []string `bns:"reward-item;repeat:4;max:0" json:"reward-item" xml:"reward-item,attr"`
	RewardItemCount      []int32 `bns:"reward-item-count;repeat:4;min:1;max:10000;default:1" json:"reward-item-count" xml:"reward-item-count,attr"`
	AccumulateGameCash   int32 `bns:"accumulate-game-cash;min:-2147483647;default:0" json:"accumulate-game-cash" xml:"accumulate-game-cash,attr"`
	Name                 string `bns:"name;max:0" json:"name" xml:"name,attr"`
	GradeImage           string `bns:"grade-image;max:256" json:"grade-image" xml:"grade-image,attr"`
	IsMaxGrade           bool `bns:"is-max-grade;max:0;default:n" json:"is-max-grade" xml:"is-max-grade,attr"`
}

// 指定表名
func (WorldAchievement) TableName() string {
	return "WorldAchievementData.xml"
}

// 指定版本
func (WorldAchievement) TableVersion() string {
	return "1.0"
}

