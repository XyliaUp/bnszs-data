package game

import (
	"bnszs-data/models"
)

// Rankingreward 模型
type Rankingreward struct {
	models.Record
	Id                                     int32 `bns:"id;key:true;required:true;min:1;max:2000000000" json:"id" xml:"id,attr"`
	Alias                                  string `bns:"alias;required:true;max:70" json:"alias" xml:"alias,attr"`
	WeekRewardExp                          int32 `bns:"week-reward-exp;max:2000000000;default:0" json:"week-reward-exp" xml:"week-reward-exp,attr"`
	WeekRewardMoney                        int32 `bns:"week-reward-money;max:2000000000;default:0" json:"week-reward-money" xml:"week-reward-money,attr"`
	WeekRewardItem                         []string `bns:"week-reward-item;repeat:4;max:0" json:"week-reward-item" xml:"week-reward-item,attr"`
	WeekRewardItemAmount                   []int32 `bns:"week-reward-item-amount;repeat:4;default:0" json:"week-reward-item-amount" xml:"week-reward-item-amount,attr"`
	SeasonRewardExp                        int32 `bns:"season-reward-exp;max:2000000000;default:0" json:"season-reward-exp" xml:"season-reward-exp,attr"`
	SeasonRewardMoney                      int32 `bns:"season-reward-money;max:2000000000;default:0" json:"season-reward-money" xml:"season-reward-money,attr"`
	SeasonRewardItem                       []string `bns:"season-reward-item;repeat:4;max:0" json:"season-reward-item" xml:"season-reward-item,attr"`
	SeasonRewardItemAmount                 []int32 `bns:"season-reward-item-amount;repeat:4;default:0" json:"season-reward-item-amount" xml:"season-reward-item-amount,attr"`
	WeekRewardCombatExpBonusRate           int16 `bns:"week-reward-combat-exp-bonus-rate;max:1000;default:0" json:"week-reward-combat-exp-bonus-rate" xml:"week-reward-combat-exp-bonus-rate,attr"`
	WeekRewardDuelPointBonusRate           int16 `bns:"week-reward-duel-point-bonus-rate;max:1000;default:0" json:"week-reward-duel-point-bonus-rate" xml:"week-reward-duel-point-bonus-rate,attr"`
	WeekRewardPartyBattlePointBonusRate    int16 `bns:"week-reward-party-battle-point-bonus-rate;max:1000;default:0" json:"week-reward-party-battle-point-bonus-rate" xml:"week-reward-party-battle-point-bonus-rate,attr"`
	WeekRewardFieldPointBonusRate          int16 `bns:"week-reward-field-point-bonus-rate;max:1000;default:0" json:"week-reward-field-point-bonus-rate" xml:"week-reward-field-point-bonus-rate,attr"`
	SeasonRewardCombatExpBonusRate         int16 `bns:"season-reward-combat-exp-bonus-rate;max:1000;default:0" json:"season-reward-combat-exp-bonus-rate" xml:"season-reward-combat-exp-bonus-rate,attr"`
	SeasonRewardDuelPointBonusRate         int16 `bns:"season-reward-duel-point-bonus-rate;max:1000;default:0" json:"season-reward-duel-point-bonus-rate" xml:"season-reward-duel-point-bonus-rate,attr"`
	SeasonRewardPartyBattlePointBonusRate  int16 `bns:"season-reward-party-battle-point-bonus-rate;max:1000;default:0" json:"season-reward-party-battle-point-bonus-rate" xml:"season-reward-party-battle-point-bonus-rate,attr"`
	SeasonRewardFieldPointBonusRate        int16 `bns:"season-reward-field-point-bonus-rate;max:1000;default:0" json:"season-reward-field-point-bonus-rate" xml:"season-reward-field-point-bonus-rate,attr"`
	SeasonRewardGuildBankMoney             int32 `bns:"season-reward-guild-bank-money;max:1000000000;default:0" json:"season-reward-guild-bank-money" xml:"season-reward-guild-bank-money,attr"`
	SeasonRewardGuildBankItem              RankingrewardSeasonRewardGuildBankItem `bns:"season-reward-guild-bank-item;repeat:5;max:0;default:none" json:"season-reward-guild-bank-item" xml:"season-reward-guild-bank-item,attr"`
	SeasonRewardGuildBankItemAmount        []int32 `bns:"season-reward-guild-bank-item-amount;repeat:5;max:30000;default:0" json:"season-reward-guild-bank-item-amount" xml:"season-reward-guild-bank-item-amount,attr"`
	GuildRankingRewardEffect               string `bns:"guild-ranking-reward-effect;max:0" json:"guild-ranking-reward-effect" xml:"guild-ranking-reward-effect,attr"`
}

// 指定表名
func (Rankingreward) TableName() string {
	return "RankingrewardData.xml"
}

// 指定版本
func (Rankingreward) TableVersion() string {
	return "0.5"
}


// RankingrewardSeasonRewardGuildBankItem 枚举类型定义
type RankingrewardSeasonRewardGuildBankItem string

const (
	RankingrewardSeasonRewardGuildBankItem_NONE RankingrewardSeasonRewardGuildBankItem = "none"
	RankingrewardSeasonRewardGuildBankItem_GEMSTONE RankingrewardSeasonRewardGuildBankItem = "gemstone"
	RankingrewardSeasonRewardGuildBankItem_MOONSTONE RankingrewardSeasonRewardGuildBankItem = "moonstone"
	RankingrewardSeasonRewardGuildBankItem_TOKENIRON RankingrewardSeasonRewardGuildBankItem = "tokeniron"
	RankingrewardSeasonRewardGuildBankItem_TOKENSILVER RankingrewardSeasonRewardGuildBankItem = "tokensilver"
	RankingrewardSeasonRewardGuildBankItem_TOKENGOLD RankingrewardSeasonRewardGuildBankItem = "tokengold"
)

func (t *RankingrewardSeasonRewardGuildBankItem) UnmarshalText(text []byte) error {
	*t = RankingrewardSeasonRewardGuildBankItem(string(text))
	return nil
}

