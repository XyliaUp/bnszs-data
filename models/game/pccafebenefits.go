package game

import (
	"bnszs-data/models"
)

// Pccafebenefits 模型
type Pccafebenefits struct {
	models.Record
	Code                                           PccafebenefitsCode `bns:"code;key:true;required:true;max:0" json:"code" xml:"code,attr"`
	Job                                            models.JobSeq `bns:"job;key:true;required:true;max:0" json:"job" xml:"job,attr"`
	Effect                                         string `bns:"effect;max:0" json:"effect" xml:"effect,attr"`
	DuelEffect                                     string `bns:"duel-effect;max:0" json:"duel-effect" xml:"duel-effect,attr"`
	PartyBattlePointBonusPercent                   int32 `bns:"party-battle-point-bonus-percent;max:100;default:0" json:"party-battle-point-bonus-percent" xml:"party-battle-point-bonus-percent,attr"`
	PartyBattleExpBonusPercent                     int32 `bns:"party-battle-exp-bonus-percent;max:100;default:0" json:"party-battle-exp-bonus-percent" xml:"party-battle-exp-bonus-percent,attr"`
	DuelPointBonusPercent                          int32 `bns:"duel-point-bonus-percent;max:100;default:0" json:"duel-point-bonus-percent" xml:"duel-point-bonus-percent,attr"`
	DuelExpBonusPercent                            int32 `bns:"duel-exp-bonus-percent;max:100;default:0" json:"duel-exp-bonus-percent" xml:"duel-exp-bonus-percent,attr"`
	FieldPlayPointBonusPercent                     int32 `bns:"field-play-point-bonus-percent;max:100;default:0" json:"field-play-point-bonus-percent" xml:"field-play-point-bonus-percent,attr"`
	NpcLootingMoneyRewardPercent                   int32 `bns:"npc-looting-money-reward-percent;max:200;default:0" json:"npc-looting-money-reward-percent" xml:"npc-looting-money-reward-percent,attr"`
	WeaponAccessoryTransformMoneyCostDiscountRate  int8 `bns:"weapon-accessory-transform-money-cost-discount-rate;max:100;default:0" json:"weapon-accessory-transform-money-cost-discount-rate" xml:"weapon-accessory-transform-money-cost-discount-rate,attr"`
	WeaponGemTransformMoneyCostDiscountRate        int8 `bns:"weapon-gem-transform-money-cost-discount-rate;max:100;default:0" json:"weapon-gem-transform-money-cost-discount-rate" xml:"weapon-gem-transform-money-cost-discount-rate,attr"`
	ItemAwakeningMoneyCostDiscountRate             int8 `bns:"item-awakening-money-cost-discount-rate;max:100;default:0" json:"item-awakening-money-cost-discount-rate" xml:"item-awakening-money-cost-discount-rate,attr"`
	DetachWeaponGemMoneyCostDiscountRate           int8 `bns:"detach-weapon-gem-money-cost-discount-rate;max:100;default:0" json:"detach-weapon-gem-money-cost-discount-rate" xml:"detach-weapon-gem-money-cost-discount-rate,attr"`
	PurifyItemDiscountRate                         int8 `bns:"purify-item-discount-rate;max:100;default:0" json:"purify-item-discount-rate" xml:"purify-item-discount-rate,attr"`
	MarketRegisterAmountTaxDiscountRate            int8 `bns:"market-register-amount-tax-discount-rate;max:100;default:0" json:"market-register-amount-tax-discount-rate" xml:"market-register-amount-tax-discount-rate,attr"`
	UnlocatedWarehouse                             bool `bns:"unlocated-warehouse;max:0;default:n" json:"unlocated-warehouse" xml:"unlocated-warehouse,attr"`
	QuestReward                                    bool `bns:"quest-reward;max:0;default:n" json:"quest-reward" xml:"quest-reward,attr"`
	QuestRewardAccountExpBonusPercent              int32 `bns:"quest-reward-account-exp-bonus-percent;max:1000;default:0" json:"quest-reward-account-exp-bonus-percent" xml:"quest-reward-account-exp-bonus-percent,attr"`
	TendencyQuestRewardAccountExpBonusPercent      int32 `bns:"tendency-quest-reward-account-exp-bonus-percent;max:1000;default:0" json:"tendency-quest-reward-account-exp-bonus-percent" xml:"tendency-quest-reward-account-exp-bonus-percent,attr"`
	ChallengeRewardAccountExpBonusPercent          int32 `bns:"challenge-reward-account-exp-bonus-percent;max:1000;default:0" json:"challenge-reward-account-exp-bonus-percent" xml:"challenge-reward-account-exp-bonus-percent,attr"`
	PetGemTransformMoneyCostDiscountRate           int8 `bns:"pet-gem-transform-money-cost-discount-rate;max:100;default:0" json:"pet-gem-transform-money-cost-discount-rate" xml:"pet-gem-transform-money-cost-discount-rate,attr"`
}

// 指定表名
func (Pccafebenefits) TableName() string {
	return "PccafebenefitsData.xml"
}

// 指定版本
func (Pccafebenefits) TableVersion() string {
	return "1.0"
}


// PccafebenefitsCode 枚举类型定义
type PccafebenefitsCode string

const (
	PccafebenefitsCode_NONE PccafebenefitsCode = "none"
	PccafebenefitsCode_NCSOFT_KOREA PccafebenefitsCode = "ncsoft-korea"
	PccafebenefitsCode_NCSOFT_JAPAN PccafebenefitsCode = "ncsoft-japan"
	PccafebenefitsCode_TENCENT_GOLD PccafebenefitsCode = "tencent-gold"
	PccafebenefitsCode_TENCENT_SILVER PccafebenefitsCode = "tencent-silver"
	PccafebenefitsCode_TENCENT_BRONZE PccafebenefitsCode = "tencent-bronze"
	PccafebenefitsCode_TENCENT_PLATINUM PccafebenefitsCode = "tencent-platinum"
	PccafebenefitsCode_GARENA PccafebenefitsCode = "garena"
	PccafebenefitsCode_RNCS PccafebenefitsCode = "rncs"
	PccafebenefitsCode_RTX_GOLD PccafebenefitsCode = "rtx-gold"
	PccafebenefitsCode_RTX_SILVER PccafebenefitsCode = "rtx-silver"
	PccafebenefitsCode_RTX_BRONZE PccafebenefitsCode = "rtx-bronze"
	PccafebenefitsCode_RTX_PLATINUM PccafebenefitsCode = "rtx-platinum"
	PccafebenefitsCode_ZNCS PccafebenefitsCode = "zncs"
	PccafebenefitsCode_ZTX_GOLD PccafebenefitsCode = "ztx-gold"
	PccafebenefitsCode_ZTX_SILVER PccafebenefitsCode = "ztx-silver"
	PccafebenefitsCode_ZTX_BRONZE PccafebenefitsCode = "ztx-bronze"
	PccafebenefitsCode_ZTX_PLATINUM PccafebenefitsCode = "ztx-platinum"
)

func (t *PccafebenefitsCode) UnmarshalText(text []byte) error {
	*t = PccafebenefitsCode(string(text))
	return nil
}

