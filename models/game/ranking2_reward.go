package game

import (
	"bnszs-data/models"
)

// Ranking2Reward 模型
type Ranking2Reward struct {
	models.Record
	Id                         int32 `bns:"id;key:true;required:true;min:1" json:"id" xml:"id,attr"`
	Alias                      string `bns:"alias;required:true;max:70" json:"alias" xml:"alias,attr"`
	Exp                        int32 `bns:"exp;default:0" json:"exp" xml:"exp,attr"`
	Money                      int32 `bns:"money;default:0" json:"money" xml:"money,attr"`
	Item                       []string `bns:"item;repeat:4;max:0" json:"item" xml:"item,attr"`
	ItemCount                  []int32 `bns:"item-count;repeat:4;min:-2147483647;default:0" json:"item-count" xml:"item-count,attr"`
	TaxRewardRate              int16 `bns:"tax-reward-rate;max:10000;default:0" json:"tax-reward-rate" xml:"tax-reward-rate,attr"`
	CombatExpBonusRate         int16 `bns:"combat-exp-bonus-rate;max:1000;default:0" json:"combat-exp-bonus-rate" xml:"combat-exp-bonus-rate,attr"`
	DuelPointBonusRate         int16 `bns:"duel-point-bonus-rate;max:1000;default:0" json:"duel-point-bonus-rate" xml:"duel-point-bonus-rate,attr"`
	PartyBattlePointBonusRate  int16 `bns:"party-battle-point-bonus-rate;max:1000;default:0" json:"party-battle-point-bonus-rate" xml:"party-battle-point-bonus-rate,attr"`
	FieldPointBonusRate        int16 `bns:"field-point-bonus-rate;max:1000;default:0" json:"field-point-bonus-rate" xml:"field-point-bonus-rate,attr"`
	GuildBankMoney             int32 `bns:"guild-bank-money;max:1000000000;default:0" json:"guild-bank-money" xml:"guild-bank-money,attr"`
	GuildBankItem              Ranking2RewardGuildBankItem `bns:"guild-bank-item;repeat:5;max:0;default:none" json:"guild-bank-item" xml:"guild-bank-item,attr"`
	GuildBankItemCount         []int32 `bns:"guild-bank-item-count;repeat:5;max:30000;default:0" json:"guild-bank-item-count" xml:"guild-bank-item-count,attr"`
	GuildRankingRewardEffect   string `bns:"guild-ranking-reward-effect;max:0" json:"guild-ranking-reward-effect" xml:"guild-ranking-reward-effect,attr"`
}

// 指定表名
func (Ranking2Reward) TableName() string {
	return "Ranking2RewardData.xml"
}

// 指定版本
func (Ranking2Reward) TableVersion() string {
	return "4.0"
}


// Ranking2RewardGuildBankItem 枚举类型定义
type Ranking2RewardGuildBankItem string

const (
	Ranking2RewardGuildBankItem_NONE Ranking2RewardGuildBankItem = "none"
	Ranking2RewardGuildBankItem_GEMSTONE Ranking2RewardGuildBankItem = "gemstone"
	Ranking2RewardGuildBankItem_MOONSTONE Ranking2RewardGuildBankItem = "moonstone"
	Ranking2RewardGuildBankItem_TOKENIRON Ranking2RewardGuildBankItem = "tokeniron"
	Ranking2RewardGuildBankItem_TOKENSILVER Ranking2RewardGuildBankItem = "tokensilver"
	Ranking2RewardGuildBankItem_TOKENGOLD Ranking2RewardGuildBankItem = "tokengold"
)

func (t *Ranking2RewardGuildBankItem) UnmarshalText(text []byte) error {
	*t = Ranking2RewardGuildBankItem(string(text))
	return nil
}

