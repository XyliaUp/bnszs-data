package game

import (
	"bnszs-data/models"
)

// WorldAchievementSeason 模型
type WorldAchievementSeason struct {
	models.Record
	Id                int32 `bns:"id;key:true;required:true;min:1" json:"id" xml:"id,attr"`
	Alias             string `bns:"alias;required:true;max:70" json:"alias" xml:"alias,attr"`
	SeasonName        string `bns:"season-name;required:true;max:70" json:"season-name" xml:"season-name,attr"`
	StartTime         string `bns:"start-time;max:0" json:"start-time" xml:"start-time,attr"`
	EndTime           string `bns:"end-time;max:0" json:"end-time" xml:"end-time,attr"`
	WorldAchievement  int32 `bns:"world-achievement;required:true;min:1;max:1000000" json:"world-achievement" xml:"world-achievement,attr"`
}

// 指定表名
func (WorldAchievementSeason) TableName() string {
	return "WorldAchievementSeasonData.xml"
}

// 指定版本
func (WorldAchievementSeason) TableVersion() string {
	return "1.1"
}

