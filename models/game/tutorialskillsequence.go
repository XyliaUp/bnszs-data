package game

import (
	"bnszs-data/models"
)

// Tutorialskillsequence 模型
type Tutorialskillsequence struct {
	models.Record
}

// 指定表名
func (Tutorialskillsequence) TableName() string {
	return "TutorialskillsequenceData.xml"
}

// 指定版本
func (Tutorialskillsequence) TableVersion() string {
	return "0.7"
}

