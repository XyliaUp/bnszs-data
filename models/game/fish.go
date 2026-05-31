package game

import (
	"bnszs-data/models"
)

// Fish 模型
type Fish struct {
	models.Record
	Id                          int16 `bns:"id;key:true;required:true;min:1;max:32767" json:"id" xml:"id,attr"`
	Alias                       string `bns:"alias;required:true;max:70" json:"alias" xml:"alias,attr"`
	FishGrade                   int8 `bns:"fish-grade;min:1;max:8;default:1" json:"fish-grade" xml:"fish-grade,attr"`
	SizeMin                     int32 `bns:"size-min;required:true;min:1;max:100000" json:"size-min" xml:"size-min,attr"`
	SizeMax                     int32 `bns:"size-max;required:true;min:1;max:100000" json:"size-max" xml:"size-max,attr"`
	AcquireLifeContentsPoint    int16 `bns:"acquire-life-contents-point;required:true;min:1;max:32767" json:"acquire-life-contents-point" xml:"acquire-life-contents-point,attr"`
	ReduceLifeContentsCqAmount  int8 `bns:"reduce-life-contents-cq-amount;required:true;min:1;max:127" json:"reduce-life-contents-cq-amount" xml:"reduce-life-contents-cq-amount,attr"`
	Name                        string `bns:"name;max:0" json:"name" xml:"name,attr"`
	Mesh                        string `bns:"mesh;required:true;max:256" json:"mesh" xml:"mesh,attr"`
	Icon                        models.Icon `bns:"icon;max:32767" json:"icon" xml:"icon,attr"`
	Col                         string `bns:"col;required:true;max:256" json:"col" xml:"col,attr"`
	Desc                        string `bns:"desc;required:true;max:100" json:"desc" xml:"desc,attr"`
	SortNum                     int16 `bns:"sort-num;required:true;min:1;max:32767" json:"sort-num" xml:"sort-num,attr"`
	Hide                        bool `bns:"hide;max:0;default:n" json:"hide" xml:"hide,attr"`
	FishingFieldGroup           []string `bns:"fishing-field-group;repeat:20;max:0" json:"fishing-field-group" xml:"fishing-field-group,attr"`
}

// 指定表名
func (Fish) TableName() string {
	return "FishData.xml"
}

// 指定版本
func (Fish) TableVersion() string {
	return "0.17"
}

