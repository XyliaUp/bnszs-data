package game

import (
	"bnszs-data/models"
)

// PcRaceSexJob 模型
type PcRaceSexJob struct {
	models.Record
	Race  models.RaceSeq `bns:"race;key:true;required:true;max:0" json:"race" xml:"race,attr"`
	Sex   models.SexSeq `bns:"sex;key:true;required:true;max:0" json:"sex" xml:"sex,attr"`
	Job   models.JobSeq `bns:"job;key:true;required:true;max:0" json:"job" xml:"job,attr"`
}

// 指定表名
func (PcRaceSexJob) TableName() string {
	return "PcRaceSexJobData.xml"
}

// 指定版本
func (PcRaceSexJob) TableVersion() string {
	return "0.3"
}

