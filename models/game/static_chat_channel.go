package game

import (
	"bnszs-data/models"
)

// StaticChatChannel 模型
type StaticChatChannel struct {
	models.Record
	Id                int32 `bns:"id;key:true;required:true;min:-2147483647;max:30000" json:"id" xml:"id,attr"`
	Alias             string `bns:"alias;required:true;max:70" json:"alias" xml:"alias,attr"`
	Name2             string `bns:"name2;max:0" json:"name2" xml:"name2,attr"`
	Partychanneltype  StaticChatChannelPartychanneltype `bns:"partychanneltype;max:0;default:none" json:"partychanneltype" xml:"partychanneltype,attr"`
}

// 指定表名
func (StaticChatChannel) TableName() string {
	return "StaticChatChannelData.xml"
}

// 指定版本
func (StaticChatChannel) TableVersion() string {
	return "1.1"
}


// StaticChatChannelPartychanneltype 枚举类型定义
type StaticChatChannelPartychanneltype string

const (
	StaticChatChannelPartychanneltype_NONE StaticChatChannelPartychanneltype = "none"
	StaticChatChannelPartychanneltype_1 StaticChatChannelPartychanneltype = "1"
	StaticChatChannelPartychanneltype_2 StaticChatChannelPartychanneltype = "2"
	StaticChatChannelPartychanneltype_3 StaticChatChannelPartychanneltype = "3"
	StaticChatChannelPartychanneltype_4 StaticChatChannelPartychanneltype = "4"
	StaticChatChannelPartychanneltype_5 StaticChatChannelPartychanneltype = "5"
	StaticChatChannelPartychanneltype_6 StaticChatChannelPartychanneltype = "6"
)

func (t *StaticChatChannelPartychanneltype) UnmarshalText(text []byte) error {
	*t = StaticChatChannelPartychanneltype(string(text))
	return nil
}

