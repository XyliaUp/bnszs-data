package game

import (
	"bnszs-data/models"
)

// MasteryGrade 模型
type MasteryGrade struct {
	models.Record
	Grade     int8 `bns:"grade;key:true;required:true;min:1;max:127" json:"grade" xml:"grade,attr"`
	Level     int8 `bns:"level;required:true;max:127" json:"level" xml:"level,attr"`
	ImageTag  string `bns:"image-tag;max:128" json:"image-tag" xml:"image-tag,attr"`
}

// 指定表名
func (MasteryGrade) TableName() string {
	return "MasteryGradeData.xml"
}

// 指定版本
func (MasteryGrade) TableVersion() string {
	return "0.1"
}

