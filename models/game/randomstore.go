package game

import (
	"bnszs-data/models"
)

// Randomstore 模型
type Randomstore struct {
	models.Record
	RandomStoreNumber                        RandomstoreRandomStoreNumber `bns:"random-store-number;key:true;required:true;max:0" json:"random-store-number" xml:"random-store-number,attr"`
	Alias                                    string `bns:"alias;required:true;max:70" json:"alias" xml:"alias,attr"`
	LimitLevel                               int8 `bns:"limit-level;min:1;max:127;default:16" json:"limit-level" xml:"limit-level,attr"`
	FreeDrawEnable                           bool `bns:"free-draw-enable;max:0;default:n" json:"free-draw-enable" xml:"free-draw-enable,attr"`
	ItemDrawEnable                           bool `bns:"item-draw-enable;max:0;default:n" json:"item-draw-enable" xml:"item-draw-enable,attr"`
	MoneyDrawEnable                          bool `bns:"money-draw-enable;max:0;default:n" json:"money-draw-enable" xml:"money-draw-enable,attr"`
	InstantPaymentDrawEnable                 bool `bns:"instant-payment-draw-enable;max:0;default:n" json:"instant-payment-draw-enable" xml:"instant-payment-draw-enable,attr"`
	ChargeOfItemDraw                         string `bns:"charge-of-item-draw;max:0" json:"charge-of-item-draw" xml:"charge-of-item-draw,attr"`
	ChargeOfMoneyDraw                        int64 `bns:"charge-of-money-draw;max:20000000000;default:0" json:"charge-of-money-draw" xml:"charge-of-money-draw,attr"`
	ChargeOfItemInstantPaymentDraw           string `bns:"charge-of-item-instant-payment-draw;max:0" json:"charge-of-item-instant-payment-draw" xml:"charge-of-item-instant-payment-draw,attr"`
	ChargeOfItemFiveTimesDraw                string `bns:"charge-of-item-five-times-draw;max:0" json:"charge-of-item-five-times-draw" xml:"charge-of-item-five-times-draw,attr"`
	ChargeOfItemCountFiveTimesDraw           int8 `bns:"charge-of-item-count-five-times-draw;min:-128;max:127;default:0" json:"charge-of-item-count-five-times-draw" xml:"charge-of-item-count-five-times-draw,attr"`
	ChargeOfMoneyFiveTimesDraw               int64 `bns:"charge-of-money-five-times-draw;max:20000000000;default:0" json:"charge-of-money-five-times-draw" xml:"charge-of-money-five-times-draw,attr"`
	ChargeOfItemInstantPaymentFiveTimesDraw  string `bns:"charge-of-item-instant-payment-five-times-draw;max:0" json:"charge-of-item-instant-payment-five-times-draw" xml:"charge-of-item-instant-payment-five-times-draw,attr"`
	FreeRewardDrawEnable                     bool `bns:"free-reward-draw-enable;max:0;default:n" json:"free-reward-draw-enable" xml:"free-reward-draw-enable,attr"`
	FreeRewardDrawAddValue                   int32 `bns:"free-reward-draw-add-value;max:10;default:1" json:"free-reward-draw-add-value" xml:"free-reward-draw-add-value,attr"`
	PremiumRewardDrawEnable                  bool `bns:"premium-reward-draw-enable;max:0;default:n" json:"premium-reward-draw-enable" xml:"premium-reward-draw-enable,attr"`
	PremiumRewardDrawPremiumDrawCount        int16 `bns:"premium-reward-draw-premium-draw-count;min:-32768;max:32767;default:95" json:"premium-reward-draw-premium-draw-count" xml:"premium-reward-draw-premium-draw-count,attr"`
	AcquireDrawRewardSetRepeatCount          int32 `bns:"acquire-draw-reward-set-repeat-count;max:30000;default:0" json:"acquire-draw-reward-set-repeat-count" xml:"acquire-draw-reward-set-repeat-count,attr"`
}

// 指定表名
func (Randomstore) TableName() string {
	return "RandomstoreData.xml"
}

// 指定版本
func (Randomstore) TableVersion() string {
	return "0.8"
}


// RandomstoreRandomStoreNumber 枚举类型定义
type RandomstoreRandomStoreNumber string

const (
	RandomstoreRandomStoreNumber_INVALID_NUMBER RandomstoreRandomStoreNumber = "invalid-number"
	RandomstoreRandomStoreNumber_RANDOM_STORE_1 RandomstoreRandomStoreNumber = "random-store-1"
	RandomstoreRandomStoreNumber_RANDOM_STORE_2 RandomstoreRandomStoreNumber = "random-store-2"
)

func (t *RandomstoreRandomStoreNumber) UnmarshalText(text []byte) error {
	*t = RandomstoreRandomStoreNumber(string(text))
	return nil
}

