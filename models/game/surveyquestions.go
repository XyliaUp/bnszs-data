package game

import (
	"bnszs-data/models"
)

// Surveyquestions 模型
type Surveyquestions struct {
	models.Record
}

// 指定表名
func (Surveyquestions) TableName() string {
	return "OutSource\\SurveyQuestions*.x16"
}

// 指定版本
func (Surveyquestions) TableVersion() string {
	return "0.1"
}

