package game

import (
	"bnszs-data/models"
)

// Customizinguimatchparam 模型
type Customizinguimatchparam struct {
	models.Record
	UiIndex     int16 `bns:"ui-index;key:true;required:true;min:-32768;max:32767" json:"ui-index" xml:"ui-index,attr"`
	Race        models.RaceSeq `bns:"race;key:true;required:true;max:0" json:"race" xml:"race,attr"`
	Sex         models.SexSeq `bns:"sex;key:true;required:true;max:0" json:"sex" xml:"sex,attr"`
	SubName     string `bns:"sub-name;max:0" json:"sub-name" xml:"sub-name,attr"`
	ParamIndex  int8 `bns:"param-index;min:-128;max:127;default:-1" json:"param-index" xml:"param-index,attr"`
}

// 指定表名
func (Customizinguimatchparam) TableName() string {
	return "CustomizinguimatchparamData.xml"
}

// 指定版本
func (Customizinguimatchparam) TableVersion() string {
	return "0.1"
}

