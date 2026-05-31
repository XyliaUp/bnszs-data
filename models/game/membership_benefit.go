package game

import (
	"bnszs-data/models"
)

// MembershipBenefit 模型
type MembershipBenefit struct {
	models.Record
	Alias         string `bns:"alias;required:true;max:70" json:"alias" xml:"alias,attr"`
	Publisher     MembershipBenefitPublisher `bns:"publisher;max:0;default:none" json:"publisher" xml:"publisher,attr"`
	BenefitType   MembershipBenefitBenefitType `bns:"benefit-type;key:true;max:0;default:none" json:"benefit-type" xml:"benefit-type,attr"`
	Value         int64 `bns:"value;min:-9223372036854775807;max:9223372036854775807;default:0" json:"value" xml:"value,attr"`
	Name2         string `bns:"name2;max:0" json:"name2" xml:"name2,attr"`
	Description   string `bns:"description;max:0" json:"description" xml:"description,attr"`
	Icon          models.Icon `bns:"icon;max:32767" json:"icon" xml:"icon,attr"`
	IconImageSet  string `bns:"icon-image-set;max:150" json:"icon-image-set" xml:"icon-image-set,attr"`
}

// 指定表名
func (MembershipBenefit) TableName() string {
	return "MembershipBenefitData.xml"
}

// 指定版本
func (MembershipBenefit) TableVersion() string {
	return "8.0"
}


// MembershipBenefitPublisher 枚举类型定义
type MembershipBenefitPublisher string

const (
	MembershipBenefitPublisher_NONE MembershipBenefitPublisher = "NONE"
	MembershipBenefitPublisher_NCK MembershipBenefitPublisher = "NCK"
	MembershipBenefitPublisher_NCA MembershipBenefitPublisher = "NCA"
	MembershipBenefitPublisher_NCJ MembershipBenefitPublisher = "NCJ"
	MembershipBenefitPublisher_NCT MembershipBenefitPublisher = "NCT"
	MembershipBenefitPublisher_INV MembershipBenefitPublisher = "INV"
	MembershipBenefitPublisher_TX MembershipBenefitPublisher = "TX"
	MembershipBenefitPublisher_NCK_NEO_GOLD MembershipBenefitPublisher = "NCK_NEO_GOLD"
)

func (t *MembershipBenefitPublisher) UnmarshalText(text []byte) error {
	*t = MembershipBenefitPublisher(string(text))
	return nil
}


// MembershipBenefitBenefitType 枚举类型定义
type MembershipBenefitBenefitType string

const (
	MembershipBenefitBenefitType_NONE MembershipBenefitBenefitType = "none"
	MembershipBenefitBenefitType_GETTABLE_BLUE_VIRTUAL_CURRENCY MembershipBenefitBenefitType = "gettable-blue-virtual-currency"
	MembershipBenefitBenefitType_DISCOUNT_MARKET_TAX MembershipBenefitBenefitType = "discount-market-tax"
	MembershipBenefitBenefitType_CONCURRENT_SALE_COUNT_BONUS MembershipBenefitBenefitType = "concurrent-sale-count-bonus"
	MembershipBenefitBenefitType_ACCUMULATED_SALE_COUNT_BONUS MembershipBenefitBenefitType = "accumulated-sale-count-bonus"
	MembershipBenefitBenefitType_UNLOCATED_WAREHOUSE MembershipBenefitBenefitType = "unlocated-warehouse"
	MembershipBenefitBenefitType_PREMIUM_DEPOSITORY MembershipBenefitBenefitType = "premium-depository"
	MembershipBenefitBenefitType_CONSUME_DEPOSITORY MembershipBenefitBenefitType = "consume-depository"
	MembershipBenefitBenefitType_STACK_SALE_BONUS MembershipBenefitBenefitType = "stack-sale-bonus"
	MembershipBenefitBenefitType_ADDITIONAL_NPC_KILL_EXP_DIFF_BY_ZONE_RULE MembershipBenefitBenefitType = "additional-npc-kill-exp-diff-by-zone-rule"
	MembershipBenefitBenefitType_ADDITIONAL_NPC_KILL_EXP_PERCENT_BY_ZONE_RULE MembershipBenefitBenefitType = "additional-npc-kill-exp-percent-by-zone-rule"
	MembershipBenefitBenefitType_ADDITIONAL_NPC_KILL_MONEY_DIFF_BY_ZONE_RULE MembershipBenefitBenefitType = "additional-npc-kill-money-diff-by-zone-rule"
	MembershipBenefitBenefitType_ADDITIONAL_NPC_KILL_MONEY_PERCENT_BY_ZONE_RULE MembershipBenefitBenefitType = "additional-npc-kill-money-percent-by-zone-rule"
	MembershipBenefitBenefitType_ACCUMULATED_PURCHASE_COUNT_BONUS MembershipBenefitBenefitType = "accumulated-purchase-count-bonus"
	MembershipBenefitBenefitType_PURCHASE_MIN_PRICE_BONUS MembershipBenefitBenefitType = "purchase-min-price-bonus"
	MembershipBenefitBenefitType_SKIP_PURCHASE_REQUIRED_QUEST MembershipBenefitBenefitType = "skip-purchase-required-quest"
	MembershipBenefitBenefitType_DISCOUNT_MONEY_POST_SEND_TAX MembershipBenefitBenefitType = "discount-money-post-send-tax"
	MembershipBenefitBenefitType_DISCOUNT_MARKET_PURCHASE_TAX MembershipBenefitBenefitType = "discount-market-purchase-tax"
	MembershipBenefitBenefitType_SKIP_MARKET_TRADE_MIN_LEVEL MembershipBenefitBenefitType = "skip-market-trade-min-level"
)

func (t *MembershipBenefitBenefitType) UnmarshalText(text []byte) error {
	*t = MembershipBenefitBenefitType(string(text))
	return nil
}

