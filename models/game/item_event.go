package game

import (
	"bnszs-data/models"
)

// ItemEvent 模型
type ItemEvent struct {
	models.Record
	Alias                string `bns:"alias;required:true;max:70" json:"alias" xml:"alias,attr"`
	EventExpirationTime  string `bns:"event-expiration-time;max:0" json:"event-expiration-time" xml:"event-expiration-time,attr"`
	Name2                string `bns:"name2;max:0" json:"name2" xml:"name2,attr"`
}

// 指定表名
func (ItemEvent) TableName() string {
	return "ItemEventData.xml"
}

// 指定版本
func (ItemEvent) TableVersion() string {
	return "2.1"
}

