package game

import (
	"bnszs-data/models"
)

// NewbieCare 模型
type NewbieCare struct {
	models.Record
	Id                    int8 `bns:"id;key:true;required:true;min:1;max:100" json:"id" xml:"id,attr"`
	Alias                 string `bns:"alias;required:true;max:70" json:"alias" xml:"alias,attr"`
	Dungeon               string `bns:"dungeon;max:0" json:"dungeon" xml:"dungeon,attr"`
	AchievementRegister   string `bns:"achievement-register;max:0" json:"achievement-register" xml:"achievement-register,attr"`
	RewardDefault         string `bns:"reward-default;max:0" json:"reward-default" xml:"reward-default,attr"`
	RewardDifficultyType  []string `bns:"reward-difficulty-type;repeat:3;max:0" json:"reward-difficulty-type" xml:"reward-difficulty-type,attr"`
	AttractionQuest       string `bns:"attraction-quest;max:0" json:"attraction-quest" xml:"attraction-quest,attr"`
}

// 指定表名
func (NewbieCare) TableName() string {
	return "NewbieCareData.xml"
}

// 指定版本
func (NewbieCare) TableVersion() string {
	return "1.0"
}

