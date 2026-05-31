package game

import (
	"bnszs-data/models"
)

// DuelBotTrainingRoomVersion 模型
type DuelBotTrainingRoomVersion struct {
	models.Record
	Alias        string `bns:"alias;required:true;max:70" json:"alias" xml:"alias,attr"`
	Version      int16 `bns:"version;min:-32768;max:32767;default:0" json:"version" xml:"version,attr"`
	TooltipInfo  string `bns:"tooltip-info;max:0" json:"tooltip-info" xml:"tooltip-info,attr"`
}

// 指定表名
func (DuelBotTrainingRoomVersion) TableName() string {
	return "DuelBotTrainingRoomVersionData.xml"
}

// 指定版本
func (DuelBotTrainingRoomVersion) TableVersion() string {
	return "0.2"
}

