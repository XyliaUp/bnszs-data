package game

import (
	"bnszs-data/models"
)

// Guilduniformslider 模型
type Guilduniformslider struct {
	models.Record
	ParamType           int32 `bns:"param-type;key:true;required:true;min:-2147483647" json:"param-type" xml:"param-type,attr"`
	MinValue            int8 `bns:"min-value;min:1;max:100;default:1" json:"min-value" xml:"min-value,attr"`
	MaxValue            int8 `bns:"max-value;min:1;max:100;default:100" json:"max-value" xml:"max-value,attr"`
	Step                int8 `bns:"step;required:true;min:1;max:127" json:"step" xml:"step,attr"`
	RequiredGuildLevel  int8 `bns:"required-guild-level;min:1;max:50;default:1" json:"required-guild-level" xml:"required-guild-level,attr"`
}

// 指定表名
func (Guilduniformslider) TableName() string {
	return "GuilduniformsliderData.xml"
}

// 指定版本
func (Guilduniformslider) TableVersion() string {
	return "0.4"
}

