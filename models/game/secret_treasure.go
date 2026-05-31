package game

import (
	"bnszs-data/models"
)

// SecretTreasure 模型
type SecretTreasure struct {
	models.Record
	Id              int16 `bns:"id;key:true;required:true;min:1;max:32767" json:"id" xml:"id,attr"`
	Item            string `bns:"item;required:true;max:0" json:"item" xml:"item,attr"`
	UsableDuration  int32 `bns:"usable-duration;required:true" json:"usable-duration" xml:"usable-duration,attr"`
	DoNotUse        bool `bns:"do-not-use;max:0;default:n" json:"do-not-use" xml:"do-not-use,attr"`
}

// 指定表名
func (SecretTreasure) TableName() string {
	return "SecretTreasureData.xml"
}

// 指定版本
func (SecretTreasure) TableVersion() string {
	return "0.1"
}

