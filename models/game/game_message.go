package game

import (
	"bnszs-data/models"
)

// GameMessage 模型
type GameMessage struct {
	models.Record
	Alias                   string `bns:"alias;required:true;max:70" json:"alias" xml:"alias,attr"`
	Category                GameMessageCategory `bns:"category;max:0;default:default" json:"category" xml:"category,attr"`
	Text                    string `bns:"text;max:0" json:"text" xml:"text,attr"`
	Chatting                bool `bns:"chatting;max:0;default:n" json:"chatting" xml:"chatting,attr"`
	ChattingFontset         string `bns:"chatting-fontset;max:256" json:"chatting-fontset" xml:"chatting-fontset,attr"`
	Headline2               bool `bns:"headline2;max:0;default:n" json:"headline2" xml:"headline2,attr"`
	Headline2Fontset        string `bns:"headline2-fontset;max:256" json:"headline2-fontset" xml:"headline2-fontset,attr"`
	HeadlineText            string `bns:"headline-text;max:0" json:"headline-text" xml:"headline-text,attr"`
	HeadlineFontset         string `bns:"headline-fontset;max:256" json:"headline-fontset" xml:"headline-fontset,attr"`
	HeadlineParticle        string `bns:"headline-particle;max:256" json:"headline-particle" xml:"headline-particle,attr"`
	BossHeadlineText        string `bns:"boss-headline-text;max:0" json:"boss-headline-text" xml:"boss-headline-text,attr"`
	BossHeadlineFontset     string `bns:"boss-headline-fontset;max:256" json:"boss-headline-fontset" xml:"boss-headline-fontset,attr"`
	SoundTrack              GameMessageSoundTrack `bns:"sound-track;max:0;default:none" json:"sound-track" xml:"sound-track,attr"`
	StopPreviousTrackSound  bool `bns:"stop-previous-track-sound;max:0;default:y" json:"stop-previous-track-sound" xml:"stop-previous-track-sound,attr"`
	DuplicationCheck        bool `bns:"duplication-check;max:0;default:y" json:"duplication-check" xml:"duplication-check,attr"`
	Sound                   string `bns:"sound;max:256" json:"sound" xml:"sound,attr"`
	SoundType               GameMessageSoundType `bns:"sound-type;max:0;default:none" json:"sound-type" xml:"sound-type,attr"`
	Sound2                  string `bns:"sound2;max:256" json:"sound2" xml:"sound2,attr"`
	Sound2Type              GameMessageSound2Type `bns:"sound2-type;max:0;default:none" json:"sound2-type" xml:"sound2-type,attr"`
	GuildBattleType         GameMessageGuildBattleType `bns:"guild-battle-type;max:0;default:none" json:"guild-battle-type" xml:"guild-battle-type,attr"`
	GuildBattleText         string `bns:"guild-battle-text;max:0" json:"guild-battle-text" xml:"guild-battle-text,attr"`
	GhostModeType           GameMessageGhostModeType `bns:"ghost-mode-type;max:0;default:none" json:"ghost-mode-type" xml:"ghost-mode-type,attr"`
}

// 指定表名
func (GameMessage) TableName() string {
	return "GameMessageData.xml"
}

// 指定版本
func (GameMessage) TableVersion() string {
	return "3.0"
}


// GameMessageCategory 枚举类型定义
type GameMessageCategory string

const (
	GameMessageCategory_NONE GameMessageCategory = "none"
	GameMessageCategory_CHAT_SIGHT GameMessageCategory = "chat-sight"
	GameMessageCategory_CHAT_PARTY GameMessageCategory = "chat-party"
	GameMessageCategory_CHAT_TEAM GameMessageCategory = "chat-team"
	GameMessageCategory_CHAT_TEAM_LEADER GameMessageCategory = "chat-team-leader"
	GameMessageCategory_CHAT_ONE GameMessageCategory = "chat-one"
	GameMessageCategory_CHAT_IN_DOMAIN GameMessageCategory = "chat-in-domain"
	GameMessageCategory_CHAT_WORLD GameMessageCategory = "chat-world"
	GameMessageCategory_CHAT_FACTION GameMessageCategory = "chat-faction"
	GameMessageCategory_CHAT_GUILD GameMessageCategory = "chat-guild"
	GameMessageCategory_CHAT_GUILD_MANAGER GameMessageCategory = "chat-guild-manager"
	GameMessageCategory_CHAT_PARTY_SEARCH GameMessageCategory = "chat-party-search"
	GameMessageCategory_CHAT_NPC GameMessageCategory = "chat-npc"
	GameMessageCategory_CHAT_GODSAY_NORMAL GameMessageCategory = "chat-godsay-normal"
	GameMessageCategory_CHAT_GODSAY_CAMPAIGN GameMessageCategory = "chat-godsay-campaign"
	GameMessageCategory_CHAT_GODSAY_EMERGENCY GameMessageCategory = "chat-godsay-emergency"
	GameMessageCategory_CHAT_FIELD_DUNGEON GameMessageCategory = "chat-field-dungeon"
	GameMessageCategory_CHAT_QQ_C2C GameMessageCategory = "chat-qq-c2c"
	GameMessageCategory_CHAT_QQ_GROUP GameMessageCategory = "chat-qq-group"
	GameMessageCategory_CHAT_GUILD_SEARCH GameMessageCategory = "chat-guild-search"
	GameMessageCategory_CHAT_WATCH GameMessageCategory = "chat-watch"
	GameMessageCategory_CHAT_FRIENDS GameMessageCategory = "chat-friends"
	GameMessageCategory_DEFAULT GameMessageCategory = "default"
	GameMessageCategory_WARNING GameMessageCategory = "warning"
	GameMessageCategory_INFO GameMessageCategory = "info"
	GameMessageCategory_PARTY GameMessageCategory = "party"
	GameMessageCategory_PARTY_MATCH GameMessageCategory = "party-match"
	GameMessageCategory_TEAM GameMessageCategory = "team"
	GameMessageCategory_FACTION GameMessageCategory = "faction"
	GameMessageCategory_GUILD GameMessageCategory = "guild"
	GameMessageCategory_GUILD_MATCH GameMessageCategory = "guild-match"
	GameMessageCategory_EXHAUSTION GameMessageCategory = "exhaustion"
	GameMessageCategory_EXHAUSTION_PC GameMessageCategory = "exhaustion-pc"
	GameMessageCategory_EXP_ACQUISITION GameMessageCategory = "exp-acquisition"
	GameMessageCategory_EXP_LOSS GameMessageCategory = "exp-loss"
	GameMessageCategory_LEVELUP GameMessageCategory = "levelup"
	GameMessageCategory_MONEY_ACQUISITION GameMessageCategory = "money-acquisition"
	GameMessageCategory_MONEY_LOSS GameMessageCategory = "money-loss"
	GameMessageCategory_ITEM_ACQUISITION GameMessageCategory = "item-acquisition"
	GameMessageCategory_ITEM_LOSS GameMessageCategory = "item-loss"
	GameMessageCategory_SKILL_BUILD_UP_POINT_ACQUISITION GameMessageCategory = "skill-build-up-point-acquisition"
	GameMessageCategory_QUEST_ACQUISITION GameMessageCategory = "quest-acquisition"
	GameMessageCategory_QUEST_COMPLETE GameMessageCategory = "quest-complete"
	GameMessageCategory_TALK_SOCIAL GameMessageCategory = "talk-social"
	GameMessageCategory_FIELD_DUNGEON GameMessageCategory = "field-dungeon"
	GameMessageCategory_QQ GameMessageCategory = "qq"
	GameMessageCategory_COMBAT_NORMAL GameMessageCategory = "combat-normal"
	GameMessageCategory_COMBAT_CRITICAL GameMessageCategory = "combat-critical"
	GameMessageCategory_COMBAT_HEAL GameMessageCategory = "combat-heal"
	GameMessageCategory_COMBAT_DEFEND GameMessageCategory = "combat-defend"
	GameMessageCategory_COMBAT_PARRY GameMessageCategory = "combat-parry"
	GameMessageCategory_COMBAT_ABNORMAL GameMessageCategory = "combat-abnormal"
	GameMessageCategory_COMBAT_ATTACKED_NORMAL GameMessageCategory = "combat-attacked-normal"
	GameMessageCategory_COMBAT_ATTACKED_CRITICAL GameMessageCategory = "combat-attacked-critical"
	GameMessageCategory_COMBAT_TARGET_HEAL GameMessageCategory = "combat-target-heal"
	GameMessageCategory_COMBAT_TARGET_DEFEND GameMessageCategory = "combat-target-defend"
	GameMessageCategory_COMBAT_TARGET_ABNORMAL GameMessageCategory = "combat-target-abnormal"
	GameMessageCategory_COMBAT_OTHER_NORMAL GameMessageCategory = "combat-other-normal"
	GameMessageCategory_COMBAT_OTHER_CRITICAL GameMessageCategory = "combat-other-critical"
	GameMessageCategory_COMBAT_OTHER_HEAL GameMessageCategory = "combat-other-heal"
	GameMessageCategory_COMBAT_OTHER_DEFEND GameMessageCategory = "combat-other-defend"
	GameMessageCategory_COMBAT_OTHER_ABNORMAL GameMessageCategory = "combat-other-abnormal"
	GameMessageCategory_COMBAT_PARTY_NORMAL GameMessageCategory = "combat-party-normal"
	GameMessageCategory_COMBAT_PARTY_CRITICAL GameMessageCategory = "combat-party-critical"
	GameMessageCategory_COMBAT_PARTY_HEAL GameMessageCategory = "combat-party-heal"
	GameMessageCategory_COMBAT_PARTY_DEFEND GameMessageCategory = "combat-party-defend"
	GameMessageCategory_COMBAT_PARTY_ABNORMAL GameMessageCategory = "combat-party-abnormal"
	GameMessageCategory_COMBAT_PARTY_ATTACKED_NORMAL GameMessageCategory = "combat-party-attacked-normal"
	GameMessageCategory_COMBAT_PARTY_ATTACKED_CRITICAL GameMessageCategory = "combat-party-attacked-critical"
	GameMessageCategory_COMBAT_PARTY_TARGET_DEFEND GameMessageCategory = "combat-party-target-defend"
	GameMessageCategory_MENTORING GameMessageCategory = "mentoring"
	GameMessageCategory_SKILL GameMessageCategory = "skill"
)

func (t *GameMessageCategory) UnmarshalText(text []byte) error {
	*t = GameMessageCategory(string(text))
	return nil
}


// GameMessageSoundTrack 枚举类型定义
type GameMessageSoundTrack string

const (
	GameMessageSoundTrack_NONE GameMessageSoundTrack = "none"
	GameMessageSoundTrack_1 GameMessageSoundTrack = "1"
	GameMessageSoundTrack_2 GameMessageSoundTrack = "2"
)

func (t *GameMessageSoundTrack) UnmarshalText(text []byte) error {
	*t = GameMessageSoundTrack(string(text))
	return nil
}


// GameMessageSoundType 枚举类型定义
type GameMessageSoundType string

const (
	GameMessageSoundType_NONE GameMessageSoundType = "none"
	GameMessageSoundType_VOICE GameMessageSoundType = "voice"
	GameMessageSoundType_EFFECT GameMessageSoundType = "effect"
)

func (t *GameMessageSoundType) UnmarshalText(text []byte) error {
	*t = GameMessageSoundType(string(text))
	return nil
}


// GameMessageSound2Type 枚举类型定义
type GameMessageSound2Type string

const (
	GameMessageSound2Type_NONE GameMessageSound2Type = "none"
	GameMessageSound2Type_VOICE GameMessageSound2Type = "voice"
	GameMessageSound2Type_EFFECT GameMessageSound2Type = "effect"
)

func (t *GameMessageSound2Type) UnmarshalText(text []byte) error {
	*t = GameMessageSound2Type(string(text))
	return nil
}


// GameMessageGuildBattleType 枚举类型定义
type GameMessageGuildBattleType string

const (
	GameMessageGuildBattleType_NONE GameMessageGuildBattleType = "none"
	GameMessageGuildBattleType_1 GameMessageGuildBattleType = "1"
	GameMessageGuildBattleType_2 GameMessageGuildBattleType = "2"
	GameMessageGuildBattleType_3 GameMessageGuildBattleType = "3"
	GameMessageGuildBattleType_4 GameMessageGuildBattleType = "4"
	GameMessageGuildBattleType_5 GameMessageGuildBattleType = "5"
)

func (t *GameMessageGuildBattleType) UnmarshalText(text []byte) error {
	*t = GameMessageGuildBattleType(string(text))
	return nil
}


// GameMessageGhostModeType 枚举类型定义
type GameMessageGhostModeType string

const (
	GameMessageGhostModeType_NONE GameMessageGhostModeType = "none"
	GameMessageGhostModeType_NORMAL GameMessageGhostModeType = "normal"
	GameMessageGhostModeType_GHOST GameMessageGhostModeType = "ghost"
)

func (t *GameMessageGhostModeType) UnmarshalText(text []byte) error {
	*t = GameMessageGhostModeType(string(text))
	return nil
}

