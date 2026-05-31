package game

import (
	"bnszs-data/models"
)

// GuildBankItem 模型
type GuildBankItem struct {
	models.Record
	BankItemType      GuildBankItemBankItemType `bns:"bank-item-type;key:true;required:true;max:0" json:"bank-item-type" xml:"bank-item-type,attr"`
	BankItem          string `bns:"bank-item;max:0" json:"bank-item" xml:"bank-item,attr"`
	BankItemRoundLot  int16 `bns:"bank-item-round-lot;min:-32768;max:32767;default:1" json:"bank-item-round-lot" xml:"bank-item-round-lot,attr"`
	BankItemMaxCount  int64 `bns:"bank-item-max-count;max:9223372036854775807;default:9223372036854775807" json:"bank-item-max-count" xml:"bank-item-max-count,attr"`
}

// 指定表名
func (GuildBankItem) TableName() string {
	return "GuildBankItemData.xml"
}

// 指定版本
func (GuildBankItem) TableVersion() string {
	return "0.2"
}


// GuildBankItemBankItemType 枚举类型定义
type GuildBankItemBankItemType string

const (
	GuildBankItemBankItemType_NONE GuildBankItemBankItemType = "none"
	GuildBankItemBankItemType_GEMSTONE GuildBankItemBankItemType = "gemstone"
	GuildBankItemBankItemType_MOONSTONE GuildBankItemBankItemType = "moonstone"
	GuildBankItemBankItemType_TOKENIRON GuildBankItemBankItemType = "tokeniron"
	GuildBankItemBankItemType_TOKENSILVER GuildBankItemBankItemType = "tokensilver"
	GuildBankItemBankItemType_TOKENGOLD GuildBankItemBankItemType = "tokengold"
)

func (t *GuildBankItemBankItemType) UnmarshalText(text []byte) error {
	*t = GuildBankItemBankItemType(string(text))
	return nil
}

