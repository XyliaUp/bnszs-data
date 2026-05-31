package game

import (
	"bnszs-data/models"
)

// Arenamatchingrule 模型
type Arenamatchingrule struct {
	models.Record
}

// 指定表名
func (Arenamatchingrule) TableName() string {
	return "ArenamatchingruleData.xml"
}

// 指定版本
func (Arenamatchingrule) TableVersion() string {
	return "0.10"
}

