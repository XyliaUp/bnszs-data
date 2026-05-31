package game

import (
	"bnszs-data/models"
)

// FactionLevel 模型
type FactionLevel struct {
	models.Record
	Level            int8 `bns:"level;key:true;required:true;min:1;max:127" json:"level" xml:"level,attr"`
	Reputation       int32 `bns:"reputation;required:true;max:200000" json:"reputation" xml:"reputation,attr"`
	GradeName        []string `bns:"grade-name;repeat:2;max:0" json:"grade-name" xml:"grade-name,attr"`
	MaxFactionScore  int32 `bns:"max-faction-score;required:true;max:100000" json:"max-faction-score" xml:"max-faction-score,attr"`
}

// 指定表名
func (FactionLevel) TableName() string {
	return "FactionLevelData.xml"
}

// 指定版本
func (FactionLevel) TableVersion() string {
	return "0.4"
}

