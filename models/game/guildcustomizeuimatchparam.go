package game

import (
	"bnszs-data/models"
)

// Guildcustomizeuimatchparam 模型
type Guildcustomizeuimatchparam struct {
	models.Record
	UiIndex     int16 `bns:"ui-index;key:true;required:true;min:-32768;max:32767" json:"ui-index" xml:"ui-index,attr"`
	SubName     string `bns:"sub-name;max:0" json:"sub-name" xml:"sub-name,attr"`
	ParamIndex  int8 `bns:"param-index;min:-128;max:127;default:-1" json:"param-index" xml:"param-index,attr"`
}

// 指定表名
func (Guildcustomizeuimatchparam) TableName() string {
	return "GuildcustomizeuimatchparamData.xml"
}

// 指定版本
func (Guildcustomizeuimatchparam) TableVersion() string {
	return "0.1"
}

