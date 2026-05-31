package game

import (
	"bnszs-data/models"
)

// Guildcustomizepreset 模型
type Guildcustomizepreset struct {
	models.Record
	Alias            string `bns:"alias;required:true;max:128" json:"alias" xml:"alias,attr"`
	CustomizeFactor  []int8 `bns:"customize-factor;repeat:28;min:-128;max:127;default:1" json:"customize-factor" xml:"customize-factor,attr"`
}

// 指定表名
func (Guildcustomizepreset) TableName() string {
	return "GuildcustomizepresetData.xml"
}

// 指定版本
func (Guildcustomizepreset) TableVersion() string {
	return "0.2"
}

