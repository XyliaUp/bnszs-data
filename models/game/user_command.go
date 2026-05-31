package game

import (
	"bnszs-data/models"
)

// UserCommand 模型
type UserCommand struct {
	models.Record
	Text                     string `bns:"text;max:0" json:"text" xml:"text,attr"`
	UserCommandCommand       UserCommandCommand `bns:"command" json:"command" xml:"command"`
	UserCommandSocial        UserCommandSocial `bns:"social" json:"social" xml:"social"`
	UserCommandSystemSocial  UserCommandSystemSocial `bns:"system-social" json:"system-social" xml:"system-social"`
	UserCommandEmoticon      UserCommandEmoticon `bns:"emoticon" json:"emoticon" xml:"emoticon"`
}

// 指定表名
func (UserCommand) TableName() string {
	return "UserCommandData.xml"
}

// 指定版本
func (UserCommand) TableVersion() string {
	return "0.41"
}


// UserCommandCommand 子结构
type UserCommandCommand struct {
	Command  UserCommandCommandCommand `bns:"command;required:true;max:0" json:"command" xml:"command,attr"`
}

// UserCommandCommandCommand 枚举类型定义
type UserCommandCommandCommand string

const (
	UserCommandCommandCommand_NONE UserCommandCommandCommand = "none"
	UserCommandCommandCommand_CHAT_SIGHT UserCommandCommandCommand = "chat-sight"
	UserCommandCommandCommand_CHAT_PARTY UserCommandCommandCommand = "chat-party"
	UserCommandCommandCommand_CHAT_WHISPER UserCommandCommandCommand = "chat-whisper"
	UserCommandCommandCommand_CHAT_IN_DOMAIN UserCommandCommandCommand = "chat-in-domain"
	UserCommandCommandCommand_CHAT_WORLD UserCommandCommandCommand = "chat-world"
	UserCommandCommandCommand_CHAT_GUILD UserCommandCommandCommand = "chat-guild"
	UserCommandCommandCommand_CHAT_GUILD_MANAGER UserCommandCommandCommand = "chat-guild-manager"
	UserCommandCommandCommand_CHAT_FACTION UserCommandCommandCommand = "chat-faction"
	UserCommandCommandCommand_CHAT_PARTY_SEARCH UserCommandCommandCommand = "chat-party-search"
	UserCommandCommandCommand_CHAT_FIELD_DUNGEON UserCommandCommandCommand = "chat-field-dungeon"
	UserCommandCommandCommand_CHAT_QQ UserCommandCommandCommand = "chat-qq"
	UserCommandCommandCommand_CHAT_TEAM UserCommandCommandCommand = "chat-team"
	UserCommandCommandCommand_CHAT_WATCH UserCommandCommandCommand = "chat-watch"
	UserCommandCommandCommand_CHAT_FRIENDS UserCommandCommandCommand = "chat-friends"
	UserCommandCommandCommand_PARTY_INVITE UserCommandCommandCommand = "party-invite"
	UserCommandCommandCommand_DUEL_INVITE UserCommandCommandCommand = "duel-invite"
	UserCommandCommandCommand_DUNGEON_INVITE UserCommandCommandCommand = "dungeon-invite"
	UserCommandCommandCommand_UNRATED_DUEL_INVITE UserCommandCommandCommand = "unrated-duel-invite"
	UserCommandCommandCommand_PARTY_SUGGEST_JOIN UserCommandCommandCommand = "party-suggest-join"
	UserCommandCommandCommand_PARTY_LEAVE UserCommandCommandCommand = "party-leave"
	UserCommandCommandCommand_GUILD_INVITE UserCommandCommandCommand = "guild-invite"
	UserCommandCommandCommand_BANISH_GUILD_MEMBER UserCommandCommandCommand = "banish-guild-member"
	UserCommandCommandCommand_GAME_TIME_INFO UserCommandCommandCommand = "game-time-info"
	UserCommandCommandCommand_TRADE_INVITE UserCommandCommandCommand = "trade-invite"
	UserCommandCommandCommand_BLACKLIST_ADD UserCommandCommandCommand = "blacklist-add"
	UserCommandCommandCommand_LINK_TO_JOIN_PARTY UserCommandCommandCommand = "link-to-join-party"
	UserCommandCommandCommand_LINK_TO_SUGGEST_JOIN_PARTY UserCommandCommandCommand = "link-to-suggest-join-party"
	UserCommandCommandCommand_ENTER_PARTY_SEARCH_CHANNEL UserCommandCommandCommand = "enter-party-search-channel"
	UserCommandCommandCommand_LEAVE_PARTY_SEARCH_CHANNEL UserCommandCommandCommand = "leave-party-search-channel"
	UserCommandCommandCommand_SOCIAL_FOLLOWING UserCommandCommandCommand = "social-following"
	UserCommandCommandCommand_HELP UserCommandCommandCommand = "help"
	UserCommandCommandCommand_SIT_DOWN UserCommandCommandCommand = "sit-down"
	UserCommandCommandCommand_POWER_BOOK UserCommandCommandCommand = "power-book"
	UserCommandCommandCommand_CHARACTER_INFO UserCommandCommandCommand = "character-info"
	UserCommandCommandCommand_DIFF_CHARACTER_INFO UserCommandCommandCommand = "diff-character-info"
	UserCommandCommandCommand_SNS UserCommandCommandCommand = "sns"
	UserCommandCommandCommand_NSHOP UserCommandCommandCommand = "nshop"
	UserCommandCommandCommand_MARKET UserCommandCommandCommand = "market"
	UserCommandCommandCommand_SKILL_POWER_BOOK UserCommandCommandCommand = "skill-power-book"
	UserCommandCommandCommand_ADD_FRIEND UserCommandCommandCommand = "add-friend"
	UserCommandCommandCommand_POSTBOX UserCommandCommandCommand = "postbox"
	UserCommandCommandCommand_TGOS UserCommandCommandCommand = "tgos"
	UserCommandCommandCommand_MESSAGE_BY_ITEM_DISTRICT UserCommandCommandCommand = "message-by-item-district"
	UserCommandCommandCommand_MESSAGE_BY_ITEM_ALL UserCommandCommandCommand = "message-by-item-all"
	UserCommandCommandCommand_WARP_TO_GUILDMEMBER UserCommandCommandCommand = "warp-to-guildmember"
	UserCommandCommandCommand_CALL_GUILDMEMBER UserCommandCommandCommand = "call-guildmember"
	UserCommandCommandCommand_WARP_TO_GUILD_CALL_AREA UserCommandCommandCommand = "warp-to-guild-call-area"
	UserCommandCommandCommand_REPORT_BOT UserCommandCommandCommand = "report-bot"
	UserCommandCommandCommand_REPORT_SPAMMER UserCommandCommandCommand = "report-spammer"
	UserCommandCommandCommand_DICE UserCommandCommandCommand = "dice"
	UserCommandCommandCommand_CHALLENGEPARTY_INVITE UserCommandCommandCommand = "challengeparty-invite"
	UserCommandCommandCommand_CHALLENGEPARTY_LEAVE UserCommandCommandCommand = "challengeparty-leave"
	UserCommandCommandCommand_CHALLENGEPARTY_BANISH UserCommandCommandCommand = "challengeparty-banish"
	UserCommandCommandCommand_GUILD_APPLY UserCommandCommandCommand = "guild-apply"
)

func (t *UserCommandCommandCommand) UnmarshalText(text []byte) error {
	*t = UserCommandCommandCommand(string(text))
	return nil
}


// UserCommandSocial 子结构
type UserCommandSocial struct {
	SocialType   UserCommandSocialSocialType `bns:"social-type;required:true;max:0" json:"social-type" xml:"social-type,attr"`
	TalkSocial   string `bns:"talk-social;max:0" json:"talk-social" xml:"talk-social,attr"`
	StateSocial  string `bns:"state-social;max:0" json:"state-social" xml:"state-social,attr"`
}

// UserCommandSocialSocialType 枚举类型定义
type UserCommandSocialSocialType string

const (
	UserCommandSocialSocialType_COMMAND UserCommandSocialSocialType = "command"
	UserCommandSocialSocialType_FILTER UserCommandSocialSocialType = "filter"
)

func (t *UserCommandSocialSocialType) UnmarshalText(text []byte) error {
	*t = UserCommandSocialSocialType(string(text))
	return nil
}


// UserCommandSystemSocial 子结构
type UserCommandSystemSocial struct {
	SystemSocialType  UserCommandSystemSocialSystemSocialType `bns:"system-social-type;required:true;max:0" json:"system-social-type" xml:"system-social-type,attr"`
	TalkSocial        string `bns:"talk-social;max:0" json:"talk-social" xml:"talk-social,attr"`
}

// UserCommandSystemSocialSystemSocialType 枚举类型定义
type UserCommandSystemSocialSystemSocialType string

const (
	UserCommandSystemSocialSystemSocialType_NONE UserCommandSystemSocialSystemSocialType = "none"
	UserCommandSystemSocialSystemSocialType_PARTY_MATCH_SOCIAL UserCommandSystemSocialSystemSocialType = "party-match-social"
)

func (t *UserCommandSystemSocialSystemSocialType) UnmarshalText(text []byte) error {
	*t = UserCommandSystemSocialSystemSocialType(string(text))
	return nil
}


// UserCommandEmoticon 子结构
type UserCommandEmoticon struct {
	Emoticon  string `bns:"emoticon;required:true;max:0" json:"emoticon" xml:"emoticon,attr"`
}
