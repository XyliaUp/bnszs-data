package game

import (
	"bnszs-data/models"
)

// Itemexchange 模型
type Itemexchange struct {
	models.Record
	Alias                   string `bns:"alias;required:true;max:70" json:"alias" xml:"alias,attr"`
	Publisher               ItemexchangePublisher `bns:"publisher;max:0;default:none" json:"publisher" xml:"publisher,attr"`
	RuleUsage               ItemexchangeRuleUsage `bns:"rule-usage;max:0;default:antique-exchange" json:"rule-usage" xml:"rule-usage,attr"`
	RequiredItem            []string `bns:"required-item;repeat:4;max:0" json:"required-item" xml:"required-item,attr"`
	RequiredItemMinLevel    []int8 `bns:"required-item-min-level;repeat:4;min:1;max:100;default:1" json:"required-item-min-level" xml:"required-item-min-level,attr"`
	RequiredItemStackCount  []int16 `bns:"required-item-stack-count;repeat:4;max:1000;default:0" json:"required-item-stack-count" xml:"required-item-stack-count,attr"`
	NormalItem              []string `bns:"normal-item;repeat:4;max:0" json:"normal-item" xml:"normal-item,attr"`
	NormalItemStackCount    []int16 `bns:"normal-item-stack-count;repeat:4;max:1000;default:0" json:"normal-item-stack-count" xml:"normal-item-stack-count,attr"`
}

// 指定表名
func (Itemexchange) TableName() string {
	return "ItemexchangeData.xml"
}

// 指定版本
func (Itemexchange) TableVersion() string {
	return "1.6"
}


// ItemexchangePublisher 枚举类型定义
type ItemexchangePublisher string

const (
	ItemexchangePublisher_NONE ItemexchangePublisher = "NONE"
	ItemexchangePublisher_NCK ItemexchangePublisher = "NCK"
	ItemexchangePublisher_NCA ItemexchangePublisher = "NCA"
	ItemexchangePublisher_NCJ ItemexchangePublisher = "NCJ"
	ItemexchangePublisher_NCT ItemexchangePublisher = "NCT"
	ItemexchangePublisher_INV ItemexchangePublisher = "INV"
	ItemexchangePublisher_TX ItemexchangePublisher = "TX"
	ItemexchangePublisher_NCK_NEO_GOLD ItemexchangePublisher = "NCK_NEO_GOLD"
)

func (t *ItemexchangePublisher) UnmarshalText(text []byte) error {
	*t = ItemexchangePublisher(string(text))
	return nil
}


// ItemexchangeRuleUsage 枚举类型定义
type ItemexchangeRuleUsage string

const (
	ItemexchangeRuleUsage_ANTIQUE_EXCHANGE ItemexchangeRuleUsage = "antique-exchange"
	ItemexchangeRuleUsage_CRYSTALLIZATION ItemexchangeRuleUsage = "crystallization"
)

func (t *ItemexchangeRuleUsage) UnmarshalText(text []byte) error {
	*t = ItemexchangeRuleUsage(string(text))
	return nil
}

