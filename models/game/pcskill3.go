package game

import (
	"bnszs-data/models"
)

// Pcskill3 模型
type Pcskill3 struct {
	models.Record
	Alias     string `bns:"alias;required:true;max:70" json:"alias" xml:"alias,attr"`
	JobStyle  Pcskill3JobStyle `bns:"job-style;max:0;default:base-1" json:"job-style" xml:"job-style,attr"`
	Skill3    []string `bns:"skill3;repeat:40;max:0" json:"skill3" xml:"skill3,attr"`
}

// 指定表名
func (Pcskill3) TableName() string {
	return "Pcskill3Data.xml"
}

// 指定版本
func (Pcskill3) TableVersion() string {
	return "0.4"
}


// Pcskill3JobStyle 枚举类型定义
type Pcskill3JobStyle string

const (
	Pcskill3JobStyle_BASE_1 Pcskill3JobStyle = "base-1"
	Pcskill3JobStyle_BASE_2 Pcskill3JobStyle = "base-2"
	Pcskill3JobStyle_BASE_3 Pcskill3JobStyle = "base-3"
	Pcskill3JobStyle_BASE_4 Pcskill3JobStyle = "base-4"
	Pcskill3JobStyle_BASE_5 Pcskill3JobStyle = "base-5"
	Pcskill3JobStyle_ADVANCED_1 Pcskill3JobStyle = "advanced-1"
	Pcskill3JobStyle_ADVANCED_2 Pcskill3JobStyle = "advanced-2"
	Pcskill3JobStyle_ADVANCED_3 Pcskill3JobStyle = "advanced-3"
	Pcskill3JobStyle_ADVANCED_4 Pcskill3JobStyle = "advanced-4"
	Pcskill3JobStyle_ADVANCED_5 Pcskill3JobStyle = "advanced-5"
)

func (t *Pcskill3JobStyle) UnmarshalText(text []byte) error {
	*t = Pcskill3JobStyle(string(text))
	return nil
}

