package game

import (
	"bnszs-data/models"
)

// Guildlevel 模型
type Guildlevel struct {
	models.Record
	Level                         int8 `bns:"level;key:true;required:true;min:1;max:50" json:"level" xml:"level,attr"`
	GuildType                     int8 `bns:"guild-type;key:true;required:true;min:1;max:2" json:"guild-type" xml:"guild-type,attr"`
	Money                         int32 `bns:"money;required:true;max:1000000000" json:"money" xml:"money,attr"`
	RequiredItem                  []string `bns:"required-item;repeat:5;max:0" json:"required-item" xml:"required-item,attr"`
	RequiredItemCount             []int32 `bns:"required-item-count;repeat:5;max:30000;default:0" json:"required-item-count" xml:"required-item-count,attr"`
	RequiredGuildPoint            int32 `bns:"required-guild-point;max:20000000000;default:0" json:"required-guild-point" xml:"required-guild-point,attr"`
	Reputation                    int32 `bns:"reputation;required:true;max:25000000" json:"reputation" xml:"reputation,attr"`
	MinMemberCount                int32 `bns:"min-member-count;required:true;max:100" json:"min-member-count" xml:"min-member-count,attr"`
	MaxMemberCount                int32 `bns:"max-member-count;required:true;max:100" json:"max-member-count" xml:"max-member-count,attr"`
	MinEnableMemberCount          int32 `bns:"min-enable-member-count;required:true;max:100" json:"min-enable-member-count" xml:"min-enable-member-count,attr"`
	GuildDiscount                 string `bns:"guild-discount;max:0" json:"guild-discount" xml:"guild-discount,attr"`
	LevelSkillImageset            []string `bns:"level-skill-imageset;repeat:10;max:100" json:"level-skill-imageset" xml:"level-skill-imageset,attr"`
	LevelSkillName                []string `bns:"level-skill-name;repeat:10;max:0" json:"level-skill-name" xml:"level-skill-name,attr"`
	LevelSkillDescription         []string `bns:"level-skill-description;repeat:10;max:0" json:"level-skill-description" xml:"level-skill-description,attr"`
	DisplayBasicSkillImageset     []string `bns:"display-basic-skill-imageset;repeat:10;max:100" json:"display-basic-skill-imageset" xml:"display-basic-skill-imageset,attr"`
	DisplayBasicSkillName         []string `bns:"display-basic-skill-name;repeat:10;max:0" json:"display-basic-skill-name" xml:"display-basic-skill-name,attr"`
	DisplayBasicSkillDescription  []string `bns:"display-basic-skill-description;repeat:10;max:0" json:"display-basic-skill-description" xml:"display-basic-skill-description,attr"`
	DisplayAddSkillImageset       []string `bns:"display-add-skill-imageset;repeat:10;max:100" json:"display-add-skill-imageset" xml:"display-add-skill-imageset,attr"`
	DisplayAddSkillName           []string `bns:"display-add-skill-name;repeat:10;max:0" json:"display-add-skill-name" xml:"display-add-skill-name,attr"`
	DisplayAddSkillDescription    []string `bns:"display-add-skill-description;repeat:10;max:0" json:"display-add-skill-description" xml:"display-add-skill-description,attr"`
	GuildcraftSmallUsableCount    int8 `bns:"guildcraft-small-usable-count;max:50;default:0" json:"guildcraft-small-usable-count" xml:"guildcraft-small-usable-count,attr"`
	GuildcraftSmallRentableCount  int8 `bns:"guildcraft-small-rentable-count;max:50;default:0" json:"guildcraft-small-rentable-count" xml:"guildcraft-small-rentable-count,attr"`
	GuildcraftBigUsableCount      int8 `bns:"guildcraft-big-usable-count;max:50;default:0" json:"guildcraft-big-usable-count" xml:"guildcraft-big-usable-count,attr"`
	GuildcraftBigRentableCount    int8 `bns:"guildcraft-big-rentable-count;max:50;default:0" json:"guildcraft-big-rentable-count" xml:"guildcraft-big-rentable-count,attr"`
	LevelupText                   string `bns:"levelup-text;max:0" json:"levelup-text" xml:"levelup-text,attr"`
}

// 指定表名
func (Guildlevel) TableName() string {
	return "GuildlevelData.xml"
}

// 指定版本
func (Guildlevel) TableVersion() string {
	return "1.11"
}

