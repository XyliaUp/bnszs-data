package game

import (
	"bnszs-data/models"
)

// PcAppearance 模型
type PcAppearance struct {
	models.Record
	Race         models.RaceSeq `bns:"race;key:true;required:true;max:0" json:"race" xml:"race,attr"`
	Job          models.JobSeq `bns:"job;key:true;required:true;max:0" json:"job" xml:"job,attr"`
	Sex          models.SexSeq `bns:"sex;key:true;required:true;max:0" json:"sex" xml:"sex,attr"`
	AnimSetName  string `bns:"anim-set-name;max:256" json:"anim-set-name" xml:"anim-set-name,attr"`
	Appearance   string `bns:"appearance;max:0" json:"appearance" xml:"appearance,attr"`
}

// 指定表名
func (PcAppearance) TableName() string {
	return "PcAppearanceData.xml"
}

// 指定版本
func (PcAppearance) TableVersion() string {
	return "0.7"
}

