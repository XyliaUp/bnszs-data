package game

import (
	"bnszs-data/models"
)

// SummonedSequence 模型
type SummonedSequence struct {
	models.Record
}

// 指定表名
func (SummonedSequence) TableName() string {
	return "SummonedSequenceData.xml"
}

// 指定版本
func (SummonedSequence) TableVersion() string {
	return "0.5"
}

