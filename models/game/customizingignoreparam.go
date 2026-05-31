package game

import (
	"bnszs-data/models"
)

// Customizingignoreparam 模型
type Customizingignoreparam struct {
	models.Record
	Race        models.RaceSeq `bns:"race;key:true;required:true;max:0" json:"race" xml:"race,attr"`
	Sex         models.SexSeq `bns:"sex;key:true;required:true;max:0" json:"sex" xml:"sex,attr"`
	ParamIndex  int8 `bns:"param-index;key:true;required:true;max:95" json:"param-index" xml:"param-index,attr"`
}

// 指定表名
func (Customizingignoreparam) TableName() string {
	return "CustomizingignoreparamData.xml"
}

// 指定版本
func (Customizingignoreparam) TableVersion() string {
	return "0.2"
}

