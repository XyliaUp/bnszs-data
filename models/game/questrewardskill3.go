package game

import (
	"bnszs-data/models"
)

// Questrewardskill3 模型
type Questrewardskill3 struct {
	models.Record
	Alias     string `bns:"alias;required:true;max:70" json:"alias" xml:"alias,attr"`
	JobStyle  Questrewardskill3JobStyle `bns:"job-style;max:0;default:base-1" json:"job-style" xml:"job-style,attr"`
	Skill3    []string `bns:"skill3;repeat:4;max:0" json:"skill3" xml:"skill3,attr"`
}

// 指定表名
func (Questrewardskill3) TableName() string {
	return "Questrewardskill3Data.xml"
}

// 指定版本
func (Questrewardskill3) TableVersion() string {
	return "0.3"
}


// Questrewardskill3JobStyle 枚举类型定义
type Questrewardskill3JobStyle string

const (
	Questrewardskill3JobStyle_BASE_1 Questrewardskill3JobStyle = "base-1"
	Questrewardskill3JobStyle_BASE_2 Questrewardskill3JobStyle = "base-2"
	Questrewardskill3JobStyle_BASE_3 Questrewardskill3JobStyle = "base-3"
	Questrewardskill3JobStyle_BASE_4 Questrewardskill3JobStyle = "base-4"
	Questrewardskill3JobStyle_BASE_5 Questrewardskill3JobStyle = "base-5"
	Questrewardskill3JobStyle_ADVANCED_1 Questrewardskill3JobStyle = "advanced-1"
	Questrewardskill3JobStyle_ADVANCED_2 Questrewardskill3JobStyle = "advanced-2"
	Questrewardskill3JobStyle_ADVANCED_3 Questrewardskill3JobStyle = "advanced-3"
	Questrewardskill3JobStyle_ADVANCED_4 Questrewardskill3JobStyle = "advanced-4"
	Questrewardskill3JobStyle_ADVANCED_5 Questrewardskill3JobStyle = "advanced-5"
)

func (t *Questrewardskill3JobStyle) UnmarshalText(text []byte) error {
	*t = Questrewardskill3JobStyle(string(text))
	return nil
}

