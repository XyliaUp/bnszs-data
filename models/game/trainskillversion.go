package game

import (
	"bnszs-data/models"
)

// Trainskillversion 模型
type Trainskillversion struct {
	models.Record
	Job      models.JobSeq `bns:"job;key:true;required:true;max:0" json:"job" xml:"job,attr"`
	Version  int32 `bns:"version;required:true;min:1" json:"version" xml:"version,attr"`
}

// 指定表名
func (Trainskillversion) TableName() string {
	return "TrainskillversionData.xml"
}

// 指定版本
func (Trainskillversion) TableVersion() string {
	return "0.1"
}

