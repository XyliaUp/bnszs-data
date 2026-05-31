package game

import (
	"bnszs-data/models"
)

// Questbonusreward 模型
type Questbonusreward struct {
	models.Record
	Id                             int64 `bns:"id;key:true;required:true;min:-9223372036854775807;max:9223372036854775807" json:"id" xml:"id,attr"`
	Alias                          string `bns:"alias;required:true;max:70" json:"alias" xml:"alias,attr"`
	NormalBonusRewardTotalCount    int8 `bns:"normal-bonus-reward-total-count;max:4;default:0" json:"normal-bonus-reward-total-count" xml:"normal-bonus-reward-total-count,attr"`
	FixedItem                      []string `bns:"fixed-item;repeat:4;max:0" json:"fixed-item" xml:"fixed-item,attr"`
	FixedItemCount                 []int16 `bns:"fixed-item-count;repeat:4;max:10000;default:0" json:"fixed-item-count" xml:"fixed-item-count,attr"`
	FixedItemTotalCount            int8 `bns:"fixed-item-total-count;min:-128;max:127;default:0" json:"fixed-item-total-count" xml:"fixed-item-total-count,attr"`
	RandomItem                     []string `bns:"random-item;repeat:120;max:0" json:"random-item" xml:"random-item,attr"`
	RandomItemStackCountMin        []int16 `bns:"random-item-stack-count-min;repeat:120;max:10000;default:0" json:"random-item-stack-count-min" xml:"random-item-stack-count-min,attr"`
	RandomItemStackCountMax        []int16 `bns:"random-item-stack-count-max;repeat:120;max:10000;default:0" json:"random-item-stack-count-max" xml:"random-item-stack-count-max,attr"`
	RandomItemSelectedCount        int8 `bns:"random-item-selected-count;max:4;default:0" json:"random-item-selected-count" xml:"random-item-selected-count,attr"`
	RandomItemTotalInputCount      int8 `bns:"random-item-total-input-count;min:-128;max:127;default:0" json:"random-item-total-input-count" xml:"random-item-total-input-count,attr"`
	RandomItemTooltipText          string `bns:"random-item-tooltip-text;max:0" json:"random-item-tooltip-text" xml:"random-item-tooltip-text,attr"`
	PaidBonusRewardTotalCount      int8 `bns:"paid-bonus-reward-total-count;max:4;default:0" json:"paid-bonus-reward-total-count" xml:"paid-bonus-reward-total-count,attr"`
	PaidItemCost                   int32 `bns:"paid-item-cost;min:-2147483647;default:0" json:"paid-item-cost" xml:"paid-item-cost,attr"`
	PaidFixedItem                  []string `bns:"paid-fixed-item;repeat:4;max:0" json:"paid-fixed-item" xml:"paid-fixed-item,attr"`
	PaidFixedItemCount             []int16 `bns:"paid-fixed-item-count;repeat:4;max:10000;default:0" json:"paid-fixed-item-count" xml:"paid-fixed-item-count,attr"`
	PaidFixedItemTotalCount        int8 `bns:"paid-fixed-item-total-count;min:-128;max:127;default:0" json:"paid-fixed-item-total-count" xml:"paid-fixed-item-total-count,attr"`
	PaidRandomItem                 []string `bns:"paid-random-item;repeat:120;max:0" json:"paid-random-item" xml:"paid-random-item,attr"`
	PaidRandomItemStackCountMin    []int16 `bns:"paid-random-item-stack-count-min;repeat:120;max:10000;default:0" json:"paid-random-item-stack-count-min" xml:"paid-random-item-stack-count-min,attr"`
	PaidRandomItemStackCountMax    []int16 `bns:"paid-random-item-stack-count-max;repeat:120;max:10000;default:0" json:"paid-random-item-stack-count-max" xml:"paid-random-item-stack-count-max,attr"`
	PaidRandomItemSelectedCount    int8 `bns:"paid-random-item-selected-count;max:4;default:0" json:"paid-random-item-selected-count" xml:"paid-random-item-selected-count,attr"`
	PaidRandomItemTotalInputCount  int8 `bns:"paid-random-item-total-input-count;min:-128;max:127;default:0" json:"paid-random-item-total-input-count" xml:"paid-random-item-total-input-count,attr"`
	PaidRandomItemTooltipText      string `bns:"paid-random-item-tooltip-text;max:0" json:"paid-random-item-tooltip-text" xml:"paid-random-item-tooltip-text,attr"`
}

// 指定表名
func (Questbonusreward) TableName() string {
	return "QuestbonusrewardData.xml"
}

// 指定版本
func (Questbonusreward) TableVersion() string {
	return "0.1"
}

