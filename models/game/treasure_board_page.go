package game

import (
	"bnszs-data/models"
)

// TreasureBoardPage 模型
type TreasureBoardPage struct {
	models.Record
	Alias                       string `bns:"alias;required:true;max:70" json:"alias" xml:"alias,attr"`
	OneTimeDrawItem             string `bns:"one-time-draw-item;max:0" json:"one-time-draw-item" xml:"one-time-draw-item,attr"`
	OneTimeDrawItemCount        int16 `bns:"one-time-draw-item-count;min:1;max:32767;default:1" json:"one-time-draw-item-count" xml:"one-time-draw-item-count,attr"`
	FiveTimesDrawItem           string `bns:"five-times-draw-item;max:0" json:"five-times-draw-item" xml:"five-times-draw-item,attr"`
	FiveTimesDrawItemCount      int16 `bns:"five-times-draw-item-count;min:1;max:32767;default:1" json:"five-times-draw-item-count" xml:"five-times-draw-item-count,attr"`
	ResetCondition              TreasureBoardPageResetCondition `bns:"reset-condition;max:0;default:normal" json:"reset-condition" xml:"reset-condition,attr"`
	ResetPriceType              TreasureBoardPageResetPriceType `bns:"reset-price-type;max:0;default:free" json:"reset-price-type" xml:"reset-price-type,attr"`
	ResetPriceItem              string `bns:"reset-price-item;max:0" json:"reset-price-item" xml:"reset-price-item,attr"`
	ResetPriceItemCount         int16 `bns:"reset-price-item-count;min:1;max:32767;default:1" json:"reset-price-item-count" xml:"reset-price-item-count,attr"`
	Quota                       string `bns:"quota;max:0" json:"quota" xml:"quota,attr"`
	RewardGradeProbWeight       []int32 `bns:"reward-grade-prob-weight;repeat:10;max:10000000;default:0" json:"reward-grade-prob-weight" xml:"reward-grade-prob-weight,attr"`
	RewardGradeTotalProbWeight  int32 `bns:"reward-grade-total-prob-weight;min:-2147483647;default:0" json:"reward-grade-total-prob-weight" xml:"reward-grade-total-prob-weight,attr"`
	DrawCountInGrade            []int32 `bns:"draw-count-in-grade;repeat:10;min:-2147483647;default:0" json:"draw-count-in-grade" xml:"draw-count-in-grade,attr"`
	MaxDrawCount                int32 `bns:"max-draw-count;min:-2147483647;default:0" json:"max-draw-count" xml:"max-draw-count,attr"`
	TreasureBoardReward         []string `bns:"treasure-board-reward;repeat:59;max:0" json:"treasure-board-reward" xml:"treasure-board-reward,attr"`
	TreasureBoardRewardGrade    []int16 `bns:"treasure-board-reward-grade;repeat:59;min:-32768;max:32767;default:0" json:"treasure-board-reward-grade" xml:"treasure-board-reward-grade,attr"`
	TreasureBoardName           string `bns:"treasure-board-name;max:0" json:"treasure-board-name" xml:"treasure-board-name,attr"`
	TreasureBoardSymbolOn       string `bns:"treasure-board-symbol-on;max:70" json:"treasure-board-symbol-on" xml:"treasure-board-symbol-on,attr"`
	TreasureBoardSymbolOff      string `bns:"treasure-board-symbol-off;max:70" json:"treasure-board-symbol-off" xml:"treasure-board-symbol-off,attr"`
}

// 指定表名
func (TreasureBoardPage) TableName() string {
	return "TreasureBoardPageData.xml"
}

// 指定版本
func (TreasureBoardPage) TableVersion() string {
	return "1.1"
}


// TreasureBoardPageResetCondition 枚举类型定义
type TreasureBoardPageResetCondition string

const (
	TreasureBoardPageResetCondition_NORMAL TreasureBoardPageResetCondition = "normal"
	TreasureBoardPageResetCondition_DRAW_ALL TreasureBoardPageResetCondition = "draw-all"
)

func (t *TreasureBoardPageResetCondition) UnmarshalText(text []byte) error {
	*t = TreasureBoardPageResetCondition(string(text))
	return nil
}


// TreasureBoardPageResetPriceType 枚举类型定义
type TreasureBoardPageResetPriceType string

const (
	TreasureBoardPageResetPriceType_FREE TreasureBoardPageResetPriceType = "free"
	TreasureBoardPageResetPriceType_ITEM TreasureBoardPageResetPriceType = "item"
)

func (t *TreasureBoardPageResetPriceType) UnmarshalText(text []byte) error {
	*t = TreasureBoardPageResetPriceType(string(text))
	return nil
}

