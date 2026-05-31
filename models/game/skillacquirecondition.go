package game

import (
	"bnszs-data/models"
)

// Skillacquirecondition 模型
type Skillacquirecondition struct {
	models.Record
	Id              int32 `bns:"id;key:true;required:true;min:1;max:200000000" json:"id" xml:"id,attr"`
	VariationIndex  int8 `bns:"variation-index;key:true;required:true;max:4" json:"variation-index" xml:"variation-index,attr"`
	VariationLevel  int8 `bns:"variation-level;key:true;required:true;max:250" json:"variation-level" xml:"variation-level,attr"`
	PcLevel         int16 `bns:"pc-level;min:1;max:100;default:1" json:"pc-level" xml:"pc-level,attr"`
	PcJob           models.JobSeq `bns:"pc-job;max:0;default:job-none" json:"pc-job" xml:"pc-job,attr"`
	TrainingName    string `bns:"training-name;max:0" json:"training-name" xml:"training-name,attr"`
	TrainingIcon    models.Icon `bns:"training-icon;max:32767" json:"training-icon" xml:"training-icon,attr"`
	MainInfo        string `bns:"main-info;max:0" json:"main-info" xml:"main-info,attr"`
	SubInfo         string `bns:"sub-info;max:0" json:"sub-info" xml:"sub-info,attr"`
}

// 指定表名
func (Skillacquirecondition) TableName() string {
	return "SkillacquireconditionData.xml"
}

// 指定版本
func (Skillacquirecondition) TableVersion() string {
	return "0.2"
}

