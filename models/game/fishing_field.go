package game

import (
	"bnszs-data/models"
)

// FishingField 模型
type FishingField struct {
	models.Record
	Id                 int16 `bns:"id;key:true;required:true;min:1;max:32767" json:"id" xml:"id,attr"`
	Alias              string `bns:"alias;required:true;max:70" json:"alias" xml:"alias,attr"`
	GradeSsFish        []string `bns:"grade-ss-fish;repeat:20;max:0" json:"grade-ss-fish" xml:"grade-ss-fish,attr"`
	GradeSFish         []string `bns:"grade-s-fish;repeat:20;max:0" json:"grade-s-fish" xml:"grade-s-fish,attr"`
	GradeAFish         []string `bns:"grade-a-fish;repeat:20;max:0" json:"grade-a-fish" xml:"grade-a-fish,attr"`
	GradeBFish         []string `bns:"grade-b-fish;repeat:20;max:0" json:"grade-b-fish" xml:"grade-b-fish,attr"`
	GradeCFish         []string `bns:"grade-c-fish;repeat:20;max:0" json:"grade-c-fish" xml:"grade-c-fish,attr"`
	BonusTime          string `bns:"bonus-time;max:0" json:"bonus-time" xml:"bonus-time,attr"`
	FishingFieldGroup  string `bns:"fishing-field-group;max:0" json:"fishing-field-group" xml:"fishing-field-group,attr"`
	BonusTimeEffect    string `bns:"bonus-time-effect;max:70" json:"bonus-time-effect" xml:"bonus-time-effect,attr"`
}

// 指定表名
func (FishingField) TableName() string {
	return "FishingFieldData.xml"
}

// 指定版本
func (FishingField) TableVersion() string {
	return "0.9"
}

