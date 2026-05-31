package game

import (
	"bnszs-data/models"
)

// Partymatch 模型
type Partymatch struct {
	models.Record
	Alias             string `bns:"alias;required:true;max:70" json:"alias" xml:"alias,attr"`
	Name              string `bns:"name;required:true;max:0" json:"name" xml:"name,attr"`
	Faction           string `bns:"faction;max:0" json:"faction" xml:"faction,attr"`
	Level             int16 `bns:"level;min:-32768;max:32767;default:0" json:"level" xml:"level,attr"`
	PartyChatChannel  string `bns:"party-chat-channel;max:0" json:"party-chat-channel" xml:"party-chat-channel,attr"`
}

// 指定表名
func (Partymatch) TableName() string {
	return "PartymatchData.xml"
}

// 指定版本
func (Partymatch) TableVersion() string {
	return "0.6"
}

