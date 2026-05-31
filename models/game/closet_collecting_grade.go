package game

import (
	"bnszs-data/models"
)

// ClosetCollectingGrade 模型
type ClosetCollectingGrade struct {
	models.Record
	Grade  int8 `bns:"grade;key:true;required:true;min:1;max:127" json:"grade" xml:"grade,attr"`
	Score  int32 `bns:"score;required:true" json:"score" xml:"score,attr"`
	Name   string `bns:"name;max:0" json:"name" xml:"name,attr"`
}

// 指定表名
func (ClosetCollectingGrade) TableName() string {
	return "ClosetCollectingGradeData.xml"
}

// 指定版本
func (ClosetCollectingGrade) TableVersion() string {
	return "0.2"
}

