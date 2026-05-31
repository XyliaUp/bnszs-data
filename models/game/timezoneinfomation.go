package game

import (
	"bnszs-data/models"
)

// Timezoneinfomation 模型
type Timezoneinfomation struct {
	models.Record
	Id           int32 `bns:"id;key:true;required:true;min:-2147483647" json:"id" xml:"id,attr"`
	Alias        string `bns:"alias;required:true;max:70" json:"alias" xml:"alias,attr"`
	BiasMinute   int32 `bns:"bias-minute;min:-2147483647;default:0" json:"bias-minute" xml:"bias-minute,attr"`
	DisplayName  string `bns:"display-name;max:0" json:"display-name" xml:"display-name,attr"`
	SortNo       int8 `bns:"sort-no;min:-128;max:127;default:0" json:"sort-no" xml:"sort-no,attr"`
}

// 指定表名
func (Timezoneinfomation) TableName() string {
	return "TimezoneinfomationData.xml"
}

// 指定版本
func (Timezoneinfomation) TableVersion() string {
	return "0.1"
}

