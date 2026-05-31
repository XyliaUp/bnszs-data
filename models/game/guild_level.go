package game

import (
	"bnszs-data/models"
)

// GuildLevel 公会等级模型
type GuildLevel struct {
	models.Record
	Level                        int8     `json:"level" xml:"level,attr"`                                                     // level
	GuildType                    int8     `json:"guild-type" xml:"guild-type,attr"`                                           // guild-type
	Money                        int32    `json:"money" xml:"money,attr"`                                                     // money
	RequiredItem                 []string `json:"required-item" xml:"required-item,attr"`                                     // required-item (repeat="5", ref="item")
	RequiredItemCount            []int32  `json:"required-item-count" xml:"required-item-count,attr"`                         // required-item-count (repeat="5")
	RequiredGuildPoint           int32    `json:"required-guild-point" xml:"required-guild-point,attr"`                       // required-guild-point
	Reputation                   int32    `json:"reputation" xml:"reputation,attr"`                                           // reputation
	MinMemberCount               int32    `json:"min-member-count" xml:"min-member-count,attr"`                               // min-member-count
	MaxMemberCount               int32    `json:"max-member-count" xml:"max-member-count,attr"`                               // max-member-count
	MinEnableMemberCount         int32    `json:"min-enable-member-count" xml:"min-enable-member-count,attr"`                 // min-enable-member-count
	GuildDiscount                string   `json:"guild-discount" xml:"guild-discount,attr"`                                   // guild-discount (ref="guild-discount")
	LevelSkillImageset           []string `json:"level-skill-imageset" xml:"level-skill-imageset,attr"`                       // level-skill-imageset (repeat="10")
	LevelSkillName               []string `json:"level-skill-name" xml:"level-skill-name,attr"`                               // level-skill-name (repeat="10", ref="text")
	LevelSkillDescription        []string `json:"level-skill-description" xml:"level-skill-description,attr"`                 // level-skill-description (repeat="10", ref="text")
	DisplayBasicSkillImageset    []string `json:"display-basic-skill-imageset" xml:"display-basic-skill-imageset,attr"`       // display-basic-skill-imageset (repeat="10")
	DisplayBasicSkillName        []string `json:"display-basic-skill-name" xml:"display-basic-skill-name,attr"`               // display-basic-skill-name (repeat="10", ref="text")
	DisplayBasicSkillDescription []string `json:"display-basic-skill-description" xml:"display-basic-skill-description,attr"` // display-basic-skill-description (repeat="10", ref="text")
	DisplayAddSkillImageset      []string `json:"display-add-skill-imageset" xml:"display-add-skill-imageset,attr"`           // display-add-skill-imageset (repeat="10")
	DisplayAddSkillName          []string `json:"display-add-skill-name" xml:"display-add-skill-name,attr"`                   // display-add-skill-name (repeat="10", ref="text")
	DisplayAddSkillDescription   []string `json:"display-add-skill-description" xml:"display-add-skill-description,attr"`     // display-add-skill-description (repeat="10", ref="text")
	GuildcraftSmallUsableCount   int8     `json:"guildcraft-small-usable-count" xml:"guildcraft-small-usable-count,attr"`     // guildcraft-small-usable-count
	GuildcraftSmallRentableCount int8     `json:"guildcraft-small-rentable-count" xml:"guildcraft-small-rentable-count,attr"` // guildcraft-small-rentable-count
	GuildcraftBigUsableCount     int8     `json:"guildcraft-big-usable-count" xml:"guildcraft-big-usable-count,attr"`         // guildcraft-big-usable-count
	GuildcraftBigRentableCount   int8     `json:"guildcraft-big-rentable-count" xml:"guildcraft-big-rentable-count,attr"`     // guildcraft-big-rentable-count
	LevelupText                  string   `json:"levelup-text" xml:"levelup-text,attr"`                                       // levelup-text (ref="text")
}

// TableName 指定表名
func (GuildLevel) TableName() string {
	return "GuildLevelData.xml"
}
