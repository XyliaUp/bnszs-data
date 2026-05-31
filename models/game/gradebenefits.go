package game

import (
	"bnszs-data/models"
)

// Gradebenefits 模型
type Gradebenefits struct {
	models.Record
	BenefitType        GradebenefitsBenefitType `bns:"benefit-type;key:true;required:true;max:0" json:"benefit-type" xml:"benefit-type,attr"`
	Level              int8 `bns:"level;key:true;required:true;min:1;max:10" json:"level" xml:"level,attr"`
	GameGradeKey       int32 `bns:"game-grade-key;required:true;min:1;max:10000000" json:"game-grade-key" xml:"game-grade-key,attr"`
	Value              int64 `bns:"value;min:-9223372036854775807;max:9223372036854775807;default:0" json:"value" xml:"value,attr"`
	Effect             string `bns:"effect;max:0" json:"effect" xml:"effect,attr"`
	StringValue        string `bns:"string-value;max:150" json:"string-value" xml:"string-value,attr"`
	EnableInArenaDuel  bool `bns:"enable-in-arena-duel;max:0;default:y" json:"enable-in-arena-duel" xml:"enable-in-arena-duel,attr"`
	Achievement        []string `bns:"achievement;repeat:4;max:0" json:"achievement" xml:"achievement,attr"`
	IconImageSet       string `bns:"icon-image-set;max:150" json:"icon-image-set" xml:"icon-image-set,attr"`
	Name               string `bns:"name;max:150" json:"name" xml:"name,attr"`
}

// 指定表名
func (Gradebenefits) TableName() string {
	return "GradebenefitsData.xml"
}

// 指定版本
func (Gradebenefits) TableVersion() string {
	return "4.1"
}


// GradebenefitsBenefitType 枚举类型定义
type GradebenefitsBenefitType string

const (
	GradebenefitsBenefitType_NONE GradebenefitsBenefitType = "none"
	GradebenefitsBenefitType_RESTORATION_TIME GradebenefitsBenefitType = "restoration-time"
	GradebenefitsBenefitType_NAMEPLATE_ICON GradebenefitsBenefitType = "nameplate-icon"
	GradebenefitsBenefitType_NAMEPLATE_ICON2 GradebenefitsBenefitType = "nameplate-icon2"
	GradebenefitsBenefitType_USE_NAMEPLATE_FONT GradebenefitsBenefitType = "use-nameplate-font"
	GradebenefitsBenefitType_USE_HYPERMOVE_SPECIAL_EFFECT GradebenefitsBenefitType = "use-hypermove-special-effect"
	GradebenefitsBenefitType_USE_HYPERMOVE_SPECIAL_EFFECT2 GradebenefitsBenefitType = "use-hypermove-special-effect2"
	GradebenefitsBenefitType_BROADCAST_RESERVED_7 GradebenefitsBenefitType = "broadcast-reserved-7"
	GradebenefitsBenefitType_BROADCAST_RESERVED_8 GradebenefitsBenefitType = "broadcast-reserved-8"
	GradebenefitsBenefitType_EFFECT_1 GradebenefitsBenefitType = "effect-1"
	GradebenefitsBenefitType_EFFECT_2 GradebenefitsBenefitType = "effect-2"
	GradebenefitsBenefitType_EFFECT_3 GradebenefitsBenefitType = "effect-3"
	GradebenefitsBenefitType_EFFECT_4 GradebenefitsBenefitType = "effect-4"
	GradebenefitsBenefitType_EFFECT_5 GradebenefitsBenefitType = "effect-5"
	GradebenefitsBenefitType_EFFECT_6 GradebenefitsBenefitType = "effect-6"
	GradebenefitsBenefitType_EFFECT_7 GradebenefitsBenefitType = "effect-7"
	GradebenefitsBenefitType_EFFECT_8 GradebenefitsBenefitType = "effect-8"
	GradebenefitsBenefitType_ACHIEVEMENT_1 GradebenefitsBenefitType = "achievement-1"
	GradebenefitsBenefitType_ACHIEVEMENT_2 GradebenefitsBenefitType = "achievement-2"
	GradebenefitsBenefitType_ACHIEVEMENT_3 GradebenefitsBenefitType = "achievement-3"
	GradebenefitsBenefitType_ACHIEVEMENT_4 GradebenefitsBenefitType = "achievement-4"
	GradebenefitsBenefitType_ACHIEVEMENT_5 GradebenefitsBenefitType = "achievement-5"
	GradebenefitsBenefitType_MAX_VITALITY2_BONUS GradebenefitsBenefitType = "max-vitality2-bonus"
	GradebenefitsBenefitType_QUEST_REWARD_MONEY_BONUS GradebenefitsBenefitType = "quest-reward-money-bonus"
	GradebenefitsBenefitType_UNLOCATED_STORE GradebenefitsBenefitType = "unlocated-store"
	GradebenefitsBenefitType_UNLOCATED_WAREHOUSE GradebenefitsBenefitType = "unlocated-warehouse"
	GradebenefitsBenefitType_CLOSET GradebenefitsBenefitType = "closet"
	GradebenefitsBenefitType_AUCTION_ESCROW GradebenefitsBenefitType = "auction-escrow"
	GradebenefitsBenefitType_CONCURRENT_SALE_COUNT_BONUS GradebenefitsBenefitType = "concurrent-sale-count-bonus"
	GradebenefitsBenefitType_ACCUMULATED_SALE_COUNT_BONUS GradebenefitsBenefitType = "accumulated-sale-count-bonus"
	GradebenefitsBenefitType_MARKET_REGISTER_AMOUNT_TAX_DISCOUNT_RATE GradebenefitsBenefitType = "market-register-amount-tax-discount-rate"
	GradebenefitsBenefitType_MONEY_MARKET_CONCURRENT_SALE_COUNT_BONUS GradebenefitsBenefitType = "money-market-concurrent-sale-count-bonus"
	GradebenefitsBenefitType_MONEY_MARKET_ACCUMULATED_SALE_COUNT_BONUS GradebenefitsBenefitType = "money-market-accumulated-sale-count-bonus"
	GradebenefitsBenefitType_WEAPON_ACCESSORY_TRANSFORM_MONEY_COST_DISCOUNT_RATE GradebenefitsBenefitType = "weapon-accessory-transform-money-cost-discount-rate"
	GradebenefitsBenefitType_WEAPON_GEM_TRANSFORM_MONEY_COST_DISCOUNT_RATE GradebenefitsBenefitType = "weapon-gem-transform-money-cost-discount-rate"
	GradebenefitsBenefitType_WEAPON_REPAIR_ITEM_COUNT_DISCOUNT_RATE GradebenefitsBenefitType = "weapon-repair-item-count-discount-rate"
	GradebenefitsBenefitType_ITEM_AWAKENING_MONEY_COST_DISCOUNT_RATE GradebenefitsBenefitType = "item-awakening-money-cost-discount-rate"
	GradebenefitsBenefitType_RANDOM_STORE_PROB_GROUP GradebenefitsBenefitType = "random-store-prob-group"
	GradebenefitsBenefitType_NPC_LOOTING_MONEY_REWARD_PERCENT GradebenefitsBenefitType = "npc-looting-money-reward-percent"
	GradebenefitsBenefitType_NPC_LOOTING_MONEY_REWARD_PERCENT_BONUS GradebenefitsBenefitType = "npc-looting-money-reward-percent-bonus"
	GradebenefitsBenefitType_DETACH_WEAPON_GEM_MONEY_COST_DISCOUNT_RATE GradebenefitsBenefitType = "detach-weapon-gem-money-cost-discount-rate"
	GradebenefitsBenefitType_INGAMESHOP_DAILY_FREE_PURCHASE GradebenefitsBenefitType = "ingameshop-daily-free-purchase"
	GradebenefitsBenefitType_INGAMESHOP_DISCOUNT GradebenefitsBenefitType = "ingameshop-discount"
	GradebenefitsBenefitType_PURIFY_ITEM_DISCOUNT_RATE GradebenefitsBenefitType = "purify-item-discount-rate"
	GradebenefitsBenefitType_MEMBERSHIP_MILEAGE GradebenefitsBenefitType = "membership-mileage"
	GradebenefitsBenefitType_DAILY_OR_ATTRACTION_QUEST_REWARD_EXP_BONUS_PERCENT GradebenefitsBenefitType = "daily-or-attraction-quest-reward-exp-bonus-percent"
	GradebenefitsBenefitType_GAME_MILEAGE_BONUS_PERCENT GradebenefitsBenefitType = "game-mileage-bonus-percent"
	GradebenefitsBenefitType_WEAPON_APPEARANCE_CHANGE_COST_MONEY_DISCOUNT_PERCENT GradebenefitsBenefitType = "weapon-appearance-change-cost-money-discount-percent"
	GradebenefitsBenefitType_PRODUCTION_EXP_BONUS_PERCENT GradebenefitsBenefitType = "production-exp-bonus-percent"
	GradebenefitsBenefitType_TELEPORT_LIMIT_TIME_DECREASE_SECOND GradebenefitsBenefitType = "teleport-limit-time-decrease-second"
	GradebenefitsBenefitType_ADDITIONAL_UNLOCATED_STORE GradebenefitsBenefitType = "additional-unlocated-store"
	GradebenefitsBenefitType_DUEL_POINT_BONUS_PERCENT GradebenefitsBenefitType = "duel-point-bonus-percent"
	GradebenefitsBenefitType_PARTY_BATTLE_POINT_BONUS_PERCENT GradebenefitsBenefitType = "party-battle-point-bonus-percent"
	GradebenefitsBenefitType_FIELD_PLAY_POINT_BONUS_PERCENT GradebenefitsBenefitType = "field-play-point-bonus-percent"
	GradebenefitsBenefitType_DUEL_EXP_BONUS_PERCENT GradebenefitsBenefitType = "duel-exp-bonus-percent"
	GradebenefitsBenefitType_PARTY_BATTLE_EXP_BONUS_PERCENT GradebenefitsBenefitType = "party-battle-exp-bonus-percent"
	GradebenefitsBenefitType_DAILY_GAME_CASH GradebenefitsBenefitType = "daily-game-cash"
	GradebenefitsBenefitType_MEMBERSHIP_ONLY_PRODUCT_PURCHASE GradebenefitsBenefitType = "membership-only-product-purchase"
	GradebenefitsBenefitType_PREMIUM_DEPOSITORY GradebenefitsBenefitType = "premium-depository"
	GradebenefitsBenefitType_QUEST_REWARD_HONGMOON GradebenefitsBenefitType = "quest-reward-hongmoon"
	GradebenefitsBenefitType_QUEST_REWARD_MEMBERSHIP GradebenefitsBenefitType = "quest-reward-membership"
	GradebenefitsBenefitType_QUEST_REWARD_ACCOUNT_EXP_BONUS_PERCENT GradebenefitsBenefitType = "quest-reward-account-exp-bonus-percent"
	GradebenefitsBenefitType_TENDENCY_QUEST_REWARD_ACCOUNT_EXP_BONUS_PERCENT GradebenefitsBenefitType = "tendency-quest-reward-account-exp-bonus-percent"
	GradebenefitsBenefitType_CHALLENGE_REWARD_ACCOUNT_EXP_BONUS_PERCENT GradebenefitsBenefitType = "challenge-reward-account-exp-bonus-percent"
	GradebenefitsBenefitType_CHALLENGE_REWARD_MONEY_BONUS_PERCENT GradebenefitsBenefitType = "challenge-reward-money-bonus-percent"
	GradebenefitsBenefitType_APPLY_MIN_ENERGY_POINT_MULTIPLE_VALUE GradebenefitsBenefitType = "apply-min-energy-point-multiple-value"
	GradebenefitsBenefitType_ITEM_IMPROVE_MONEY_COST_DISCOUNT_RATE GradebenefitsBenefitType = "item-improve-money-cost-discount-rate"
	GradebenefitsBenefitType_CONSUME_DEPOSITORY GradebenefitsBenefitType = "consume-depository"
	GradebenefitsBenefitType_PET_GEM_TRANSFORM_MONEY_COST_DISCOUNT_RATE GradebenefitsBenefitType = "pet-gem-transform-money-cost-discount-rate"
	GradebenefitsBenefitType_ITEM_COMBINATION_COST_DISCOUNT_RATE GradebenefitsBenefitType = "item-combination-cost-discount-rate"
	GradebenefitsBenefitType_DRAW_OPTION_COST_DISCOUNT_RATE GradebenefitsBenefitType = "draw-option-cost-discount-rate"
	GradebenefitsBenefitType_ETC_BENEFITS GradebenefitsBenefitType = "etc-benefits"
	GradebenefitsBenefitType_EXTERNAL_DAILY_MEMBERSHIP_MILEAGE GradebenefitsBenefitType = "external-daily-membership-mileage"
	GradebenefitsBenefitType_FATIGABILITY_REDUCTION_RATE GradebenefitsBenefitType = "fatigability-reduction-rate"
)

func (t *GradebenefitsBenefitType) UnmarshalText(text []byte) error {
	*t = GradebenefitsBenefitType(string(text))
	return nil
}

