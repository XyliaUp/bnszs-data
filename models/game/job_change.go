package game

import (
	"bnszs-data/models"
)

// JobChange 模型
type JobChange struct {
	models.Record
	Id                       int32 `bns:"id;key:true;required:true;min:1" json:"id" xml:"id,attr"`
	Alias                    string `bns:"alias;required:true;max:70" json:"alias" xml:"alias,attr"`
	Zone                     string `bns:"zone;required:true;max:0" json:"zone" xml:"zone,attr"`
	CostItem                 string `bns:"cost-item;required:true;max:0" json:"cost-item" xml:"cost-item,attr"`
	RequiredLevel            int8 `bns:"required-level;max:100;default:0" json:"required-level" xml:"required-level,attr"`
	RequiredMasteryLevel     int8 `bns:"required-mastery-level;max:100;default:0" json:"required-mastery-level" xml:"required-mastery-level,attr"`
	RequiredQuestId          []int16 `bns:"required-quest-id;repeat:2;min:-32768;max:32767;default:0" json:"required-quest-id" xml:"required-quest-id,attr"`
	RequiredAchievementId    int16 `bns:"required-achievement-id;max:32767;default:0" json:"required-achievement-id" xml:"required-achievement-id,attr"`
	RequiredAchievementStep  int16 `bns:"required-achievement-step;max:32767;default:0" json:"required-achievement-step" xml:"required-achievement-step,attr"`
	Appearance               []string `bns:"appearance;repeat:7;max:0" json:"appearance" xml:"appearance,attr"`
}

// 指定表名
func (JobChange) TableName() string {
	return "JobChangeData.xml"
}

// 指定版本
func (JobChange) TableVersion() string {
	return "3.2"
}

