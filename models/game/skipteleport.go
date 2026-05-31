package game

import (
	"bnszs-data/models"
)

// Skipteleport 模型
type Skipteleport struct {
	models.Record
	Id            int32 `bns:"id;key:true;required:true;min:1" json:"id" xml:"id,attr"`
	Level         int16 `bns:"level;required:true;min:1;max:100" json:"level" xml:"level,attr"`
	MasteryLevel  int16 `bns:"mastery-level;max:100;default:0" json:"mastery-level" xml:"mastery-level,attr"`
}

// 指定表名
func (Skipteleport) TableName() string {
	return "SkipteleportData.xml"
}

// 指定版本
func (Skipteleport) TableVersion() string {
	return "1.0"
}

