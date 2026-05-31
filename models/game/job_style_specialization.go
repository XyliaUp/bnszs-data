package game

import (
	"bnszs-data/models"
)

// JobStyleSpecialization 模型
type JobStyleSpecialization struct {
	models.Record
	Alias                      string `bns:"alias;required:true;max:70" json:"alias" xml:"alias,attr"`
	SpecializationTagImageset  string `bns:"specialization-tag-imageset;max:256" json:"specialization-tag-imageset" xml:"specialization-tag-imageset,attr"`
	Description                string `bns:"description;max:0" json:"description" xml:"description,attr"`
}

// 指定表名
func (JobStyleSpecialization) TableName() string {
	return "JobStyleSpecializationData.xml"
}

// 指定版本
func (JobStyleSpecialization) TableVersion() string {
	return "1.0"
}

