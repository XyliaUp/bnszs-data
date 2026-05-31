package game

import (
	"bnszs-data/models"
)

// GuildMemberGradeAuthority 模型
type GuildMemberGradeAuthority struct {
	models.Record
	Authority     GuildMemberGradeAuthorityAuthority `bns:"authority;key:true;required:true;max:0" json:"authority" xml:"authority,attr"`
	GuildType     int8 `bns:"guild-type;key:true;required:true;min:1;max:2" json:"guild-type" xml:"guild-type,attr"`
	Editable      []bool `bns:"editable;repeat:5;max:0;default:n" json:"editable" xml:"editable,attr"`
	InitialValue  []bool `bns:"initial-value;repeat:5;max:0;default:n" json:"initial-value" xml:"initial-value,attr"`
}

// 指定表名
func (GuildMemberGradeAuthority) TableName() string {
	return "GuildMemberGradeAuthorityData.xml"
}

// 指定版本
func (GuildMemberGradeAuthority) TableVersion() string {
	return "0.11"
}


// GuildMemberGradeAuthorityAuthority 枚举类型定义
type GuildMemberGradeAuthorityAuthority string

const (
	GuildMemberGradeAuthorityAuthority_NONE GuildMemberGradeAuthorityAuthority = "none"
	GuildMemberGradeAuthorityAuthority_CHANGE_GUILDMEMBER_GRADE_BY_PERMISSION GuildMemberGradeAuthorityAuthority = "change-guildmember-grade-by-permission"
	GuildMemberGradeAuthorityAuthority_BANISH_GUILDMEMBER GuildMemberGradeAuthorityAuthority = "banish-guildmember"
	GuildMemberGradeAuthorityAuthority_CHANGE_GUILDMEMBER_GRADE GuildMemberGradeAuthorityAuthority = "change-guildmember-grade"
	GuildMemberGradeAuthorityAuthority_EDIT_GUILD_NOTIFICATION_MESSAGE GuildMemberGradeAuthorityAuthority = "edit-guild-notification-message"
	GuildMemberGradeAuthorityAuthority_INVITE_GUILDMEMBER GuildMemberGradeAuthorityAuthority = "invite-guildmember"
	GuildMemberGradeAuthorityAuthority_GUILD_LEVEL_UP GuildMemberGradeAuthorityAuthority = "guild-level-up"
	GuildMemberGradeAuthorityAuthority_CONTROL_SMALL_CRAFT GuildMemberGradeAuthorityAuthority = "control-small-craft"
	GuildMemberGradeAuthorityAuthority_CONTROL_BIG_CRAFT GuildMemberGradeAuthorityAuthority = "control-big-craft"
	GuildMemberGradeAuthorityAuthority_WARP_TO_GUILDMEMBER GuildMemberGradeAuthorityAuthority = "warp-to-guildmember"
	GuildMemberGradeAuthorityAuthority_CALL_GUILDMEMBER GuildMemberGradeAuthorityAuthority = "call-guildmember"
	GuildMemberGradeAuthorityAuthority_OFFICER_CHAT GuildMemberGradeAuthorityAuthority = "officer-chat"
	GuildMemberGradeAuthorityAuthority_VOICE_CHAT_1 GuildMemberGradeAuthorityAuthority = "voice-chat-1"
	GuildMemberGradeAuthorityAuthority_VOICE_CHAT_2 GuildMemberGradeAuthorityAuthority = "voice-chat-2"
	GuildMemberGradeAuthorityAuthority_UNIFORM_DESIGNER GuildMemberGradeAuthorityAuthority = "uniform-designer"
	GuildMemberGradeAuthorityAuthority_EDIT_FLAG_BEARER GuildMemberGradeAuthorityAuthority = "edit-flag-bearer"
	GuildMemberGradeAuthorityAuthority_GUILD_PR GuildMemberGradeAuthorityAuthority = "guild-pr"
	GuildMemberGradeAuthorityAuthority_ACCEPT_GUILDMEMBER GuildMemberGradeAuthorityAuthority = "accept-guildmember"
	GuildMemberGradeAuthorityAuthority_PURCHASE_GUILD_BENEFIT GuildMemberGradeAuthorityAuthority = "purchase-guild-benefit"
)

func (t *GuildMemberGradeAuthorityAuthority) UnmarshalText(text []byte) error {
	*t = GuildMemberGradeAuthorityAuthority(string(text))
	return nil
}

