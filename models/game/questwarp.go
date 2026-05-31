package game

import (
	"bnszs-data/models"
)

// Questwarp 模型
type Questwarp struct {
	models.Record
	QuestId        int16 `bns:"quest-id;key:true;required:true;min:1;max:32001" json:"quest-id" xml:"quest-id,attr"`
	MissionStepId  int8 `bns:"mission-step-id;key:true;required:true;min:1;max:16" json:"mission-step-id" xml:"mission-step-id,attr"`
	Zone           string `bns:"zone;max:0" json:"zone" xml:"zone,attr"`
	X              int16 `bns:"x;required:true;min:-32000;max:31999" json:"x" xml:"x,attr"`
	Y              int16 `bns:"y;required:true;min:-32000;max:31999" json:"y" xml:"y,attr"`
	Z              int16 `bns:"z;required:true;min:-32000;max:31999" json:"z" xml:"z,attr"`
	Yaw            int16 `bns:"yaw;required:true;min:-32000;max:31999" json:"yaw" xml:"yaw,attr"`
}

// 指定表名
func (Questwarp) TableName() string {
	return "QuestwarpData.xml"
}

// 指定版本
func (Questwarp) TableVersion() string {
	return "1.0"
}

