package game

import (
	"bnszs-data/models"
)

// ChatChannelOption 模型
type ChatChannelOption struct {
	models.Record
	Id              int64 `bns:"id;key:true;required:true;min:-9223372036854775807;max:9223372036854775807" json:"id" xml:"id,attr"`
	Category        ChatChannelOptionCategory `bns:"category;max:0;default:none" json:"category" xml:"category,attr"`
	FontColorIndex  int8 `bns:"font-color-index;min:1;max:127;default:1" json:"font-color-index" xml:"font-color-index,attr"`
	Group           ChatChannelOptionGroup `bns:"group;max:0;default:none" json:"group" xml:"group,attr"`
	Modifiable      bool `bns:"modifiable;max:0;default:y" json:"modifiable" xml:"modifiable,attr"`
}

// 指定表名
func (ChatChannelOption) TableName() string {
	return "ChatChannelOptionData.xml"
}

// 指定版本
func (ChatChannelOption) TableVersion() string {
	return "0.2"
}


// ChatChannelOptionCategory 枚举类型定义
type ChatChannelOptionCategory string

const (
	ChatChannelOptionCategory_NONE ChatChannelOptionCategory = "none"
	ChatChannelOptionCategory_CHAT_SIGHT ChatChannelOptionCategory = "chat-sight"
	ChatChannelOptionCategory_CHAT_PARTY ChatChannelOptionCategory = "chat-party"
	ChatChannelOptionCategory_CHAT_TEAM ChatChannelOptionCategory = "chat-team"
	ChatChannelOptionCategory_CHAT_TEAM_LEADER ChatChannelOptionCategory = "chat-team-leader"
	ChatChannelOptionCategory_CHAT_ONE ChatChannelOptionCategory = "chat-one"
	ChatChannelOptionCategory_CHAT_IN_DOMAIN ChatChannelOptionCategory = "chat-in-domain"
	ChatChannelOptionCategory_CHAT_WORLD ChatChannelOptionCategory = "chat-world"
	ChatChannelOptionCategory_CHAT_FACTION ChatChannelOptionCategory = "chat-faction"
	ChatChannelOptionCategory_CHAT_GUILD ChatChannelOptionCategory = "chat-guild"
	ChatChannelOptionCategory_CHAT_GUILD_MANAGER ChatChannelOptionCategory = "chat-guild-manager"
	ChatChannelOptionCategory_CHAT_PARTY_SEARCH ChatChannelOptionCategory = "chat-party-search"
	ChatChannelOptionCategory_CHAT_NPC ChatChannelOptionCategory = "chat-npc"
	ChatChannelOptionCategory_CHAT_GODSAY_NORMAL ChatChannelOptionCategory = "chat-godsay-normal"
	ChatChannelOptionCategory_CHAT_GODSAY_CAMPAIGN ChatChannelOptionCategory = "chat-godsay-campaign"
	ChatChannelOptionCategory_CHAT_GODSAY_EMERGENCY ChatChannelOptionCategory = "chat-godsay-emergency"
	ChatChannelOptionCategory_CHAT_FIELD_DUNGEON ChatChannelOptionCategory = "chat-field-dungeon"
	ChatChannelOptionCategory_CHAT_QQ_C2C ChatChannelOptionCategory = "chat-qq-c2c"
	ChatChannelOptionCategory_CHAT_QQ_GROUP ChatChannelOptionCategory = "chat-qq-group"
	ChatChannelOptionCategory_CHAT_GUILD_SEARCH ChatChannelOptionCategory = "chat-guild-search"
	ChatChannelOptionCategory_CHAT_WATCH ChatChannelOptionCategory = "chat-watch"
	ChatChannelOptionCategory_CHAT_FRIENDS ChatChannelOptionCategory = "chat-friends"
	ChatChannelOptionCategory_DEFAULT ChatChannelOptionCategory = "default"
	ChatChannelOptionCategory_WARNING ChatChannelOptionCategory = "warning"
	ChatChannelOptionCategory_INFO ChatChannelOptionCategory = "info"
	ChatChannelOptionCategory_PARTY ChatChannelOptionCategory = "party"
	ChatChannelOptionCategory_PARTY_MATCH ChatChannelOptionCategory = "party-match"
	ChatChannelOptionCategory_TEAM ChatChannelOptionCategory = "team"
	ChatChannelOptionCategory_FACTION ChatChannelOptionCategory = "faction"
	ChatChannelOptionCategory_GUILD ChatChannelOptionCategory = "guild"
	ChatChannelOptionCategory_GUILD_MATCH ChatChannelOptionCategory = "guild-match"
	ChatChannelOptionCategory_EXHAUSTION ChatChannelOptionCategory = "exhaustion"
	ChatChannelOptionCategory_EXHAUSTION_PC ChatChannelOptionCategory = "exhaustion-pc"
	ChatChannelOptionCategory_EXP_ACQUISITION ChatChannelOptionCategory = "exp-acquisition"
	ChatChannelOptionCategory_EXP_LOSS ChatChannelOptionCategory = "exp-loss"
	ChatChannelOptionCategory_LEVELUP ChatChannelOptionCategory = "levelup"
	ChatChannelOptionCategory_MONEY_ACQUISITION ChatChannelOptionCategory = "money-acquisition"
	ChatChannelOptionCategory_MONEY_LOSS ChatChannelOptionCategory = "money-loss"
	ChatChannelOptionCategory_ITEM_ACQUISITION ChatChannelOptionCategory = "item-acquisition"
	ChatChannelOptionCategory_ITEM_LOSS ChatChannelOptionCategory = "item-loss"
	ChatChannelOptionCategory_SKILL_BUILD_UP_POINT_ACQUISITION ChatChannelOptionCategory = "skill-build-up-point-acquisition"
	ChatChannelOptionCategory_QUEST_ACQUISITION ChatChannelOptionCategory = "quest-acquisition"
	ChatChannelOptionCategory_QUEST_COMPLETE ChatChannelOptionCategory = "quest-complete"
	ChatChannelOptionCategory_TALK_SOCIAL ChatChannelOptionCategory = "talk-social"
	ChatChannelOptionCategory_FIELD_DUNGEON ChatChannelOptionCategory = "field-dungeon"
	ChatChannelOptionCategory_QQ ChatChannelOptionCategory = "qq"
	ChatChannelOptionCategory_COMBAT_NORMAL ChatChannelOptionCategory = "combat-normal"
	ChatChannelOptionCategory_COMBAT_CRITICAL ChatChannelOptionCategory = "combat-critical"
	ChatChannelOptionCategory_COMBAT_HEAL ChatChannelOptionCategory = "combat-heal"
	ChatChannelOptionCategory_COMBAT_DEFEND ChatChannelOptionCategory = "combat-defend"
	ChatChannelOptionCategory_COMBAT_PARRY ChatChannelOptionCategory = "combat-parry"
	ChatChannelOptionCategory_COMBAT_ABNORMAL ChatChannelOptionCategory = "combat-abnormal"
	ChatChannelOptionCategory_COMBAT_ATTACKED_NORMAL ChatChannelOptionCategory = "combat-attacked-normal"
	ChatChannelOptionCategory_COMBAT_ATTACKED_CRITICAL ChatChannelOptionCategory = "combat-attacked-critical"
	ChatChannelOptionCategory_COMBAT_TARGET_HEAL ChatChannelOptionCategory = "combat-target-heal"
	ChatChannelOptionCategory_COMBAT_TARGET_DEFEND ChatChannelOptionCategory = "combat-target-defend"
	ChatChannelOptionCategory_COMBAT_TARGET_ABNORMAL ChatChannelOptionCategory = "combat-target-abnormal"
	ChatChannelOptionCategory_COMBAT_OTHER_NORMAL ChatChannelOptionCategory = "combat-other-normal"
	ChatChannelOptionCategory_COMBAT_OTHER_CRITICAL ChatChannelOptionCategory = "combat-other-critical"
	ChatChannelOptionCategory_COMBAT_OTHER_HEAL ChatChannelOptionCategory = "combat-other-heal"
	ChatChannelOptionCategory_COMBAT_OTHER_DEFEND ChatChannelOptionCategory = "combat-other-defend"
	ChatChannelOptionCategory_COMBAT_OTHER_ABNORMAL ChatChannelOptionCategory = "combat-other-abnormal"
	ChatChannelOptionCategory_COMBAT_PARTY_NORMAL ChatChannelOptionCategory = "combat-party-normal"
	ChatChannelOptionCategory_COMBAT_PARTY_CRITICAL ChatChannelOptionCategory = "combat-party-critical"
	ChatChannelOptionCategory_COMBAT_PARTY_HEAL ChatChannelOptionCategory = "combat-party-heal"
	ChatChannelOptionCategory_COMBAT_PARTY_DEFEND ChatChannelOptionCategory = "combat-party-defend"
	ChatChannelOptionCategory_COMBAT_PARTY_ABNORMAL ChatChannelOptionCategory = "combat-party-abnormal"
	ChatChannelOptionCategory_COMBAT_PARTY_ATTACKED_NORMAL ChatChannelOptionCategory = "combat-party-attacked-normal"
	ChatChannelOptionCategory_COMBAT_PARTY_ATTACKED_CRITICAL ChatChannelOptionCategory = "combat-party-attacked-critical"
	ChatChannelOptionCategory_COMBAT_PARTY_TARGET_DEFEND ChatChannelOptionCategory = "combat-party-target-defend"
	ChatChannelOptionCategory_MENTORING ChatChannelOptionCategory = "mentoring"
	ChatChannelOptionCategory_SKILL ChatChannelOptionCategory = "skill"
)

func (t *ChatChannelOptionCategory) UnmarshalText(text []byte) error {
	*t = ChatChannelOptionCategory(string(text))
	return nil
}


// ChatChannelOptionGroup 枚举类型定义
type ChatChannelOptionGroup string

const (
	ChatChannelOptionGroup_NONE ChatChannelOptionGroup = "none"
	ChatChannelOptionGroup_CHAT ChatChannelOptionGroup = "chat"
	ChatChannelOptionGroup_CHAT2 ChatChannelOptionGroup = "chat2"
	ChatChannelOptionGroup_SYSTEM ChatChannelOptionGroup = "system"
	ChatChannelOptionGroup_COMBAT ChatChannelOptionGroup = "combat"
)

func (t *ChatChannelOptionGroup) UnmarshalText(text []byte) error {
	*t = ChatChannelOptionGroup(string(text))
	return nil
}

