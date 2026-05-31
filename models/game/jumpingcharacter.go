package game

import (
	"bnszs-data/models"
)

// Jumpingcharacter 模型
type Jumpingcharacter struct {
	models.Record
	Alias               string `bns:"alias;required:true;max:70" json:"alias" xml:"alias,attr"`
	Job                 models.JobSeq `bns:"job;key:true;required:true;max:0" json:"job" xml:"job,attr"`
	JumpingLevel        int16 `bns:"jumping-level;key:true;required:true;min:1;max:100" json:"jumping-level" xml:"jumping-level,attr"`
	ConditionLevel      int16 `bns:"condition-level;min:1;max:100;default:45" json:"condition-level" xml:"condition-level,attr"`
	TutorialZone        []string `bns:"tutorial-zone;repeat:4;max:0" json:"tutorial-zone" xml:"tutorial-zone,attr"`
	TrainQuest          string `bns:"train-quest;required:true;max:0" json:"train-quest" xml:"train-quest,attr"`
	SkipMsgAchievement  string `bns:"skip-msg-achievement;max:0" json:"skip-msg-achievement" xml:"skip-msg-achievement,attr"`
	CreationEnable      bool `bns:"creation-enable;required:true;max:0" json:"creation-enable" xml:"creation-enable,attr"`
}

// 指定表名
func (Jumpingcharacter) TableName() string {
	return "JumpingcharacterData.xml"
}

// 指定版本
func (Jumpingcharacter) TableVersion() string {
	return "1.0"
}

