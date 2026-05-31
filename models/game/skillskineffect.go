package game

import (
	"bnszs-data/models"
)

// Skillskineffect 模型
type Skillskineffect struct {
	models.Record
	Id                        int32 `bns:"id;key:true;required:true;min:1;max:200000000" json:"id" xml:"id,attr"`
	SkillskinId               int16 `bns:"skillskin-id;key:true;required:true;min:1;max:3000" json:"skillskin-id" xml:"skillskin-id,attr"`
	NormalComponent           string `bns:"normal-component;max:256" json:"normal-component" xml:"normal-component,attr"`
	CriticalComponent         string `bns:"critical-component;max:256" json:"critical-component" xml:"critical-component,attr"`
	BackNormalComponent       string `bns:"back-normal-component;max:256" json:"back-normal-component" xml:"back-normal-component,attr"`
	BackCriticalComponent     string `bns:"back-critical-component;max:256" json:"back-critical-component" xml:"back-critical-component,attr"`
	BuffContinuanceComponent  string `bns:"buff-continuance-component;max:256" json:"buff-continuance-component" xml:"buff-continuance-component,attr"`
	ImmuneBuffComponent       string `bns:"immune-buff-component;max:256" json:"immune-buff-component" xml:"immune-buff-component,attr"`
}

// 指定表名
func (Skillskineffect) TableName() string {
	return "SkillskineffectData.xml"
}

// 指定版本
func (Skillskineffect) TableVersion() string {
	return "1.1"
}

