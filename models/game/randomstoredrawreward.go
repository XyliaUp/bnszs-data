package game

import (
	"bnszs-data/models"
)

// Randomstoredrawreward 模型
type Randomstoredrawreward struct {
	models.Record
	Id                   int16 `bns:"id;key:true;required:true;min:1;max:32767" json:"id" xml:"id,attr"`
	Alias                string `bns:"alias;required:true;max:70" json:"alias" xml:"alias,attr"`
	RandomStoreNumber    RandomstoredrawrewardRandomStoreNumber `bns:"random-store-number;key:true;required:true;max:0" json:"random-store-number" xml:"random-store-number,attr"`
	RequiredDrawCount    int32 `bns:"required-draw-count;key:true;required:true;min:-2147483647" json:"required-draw-count" xml:"required-draw-count,attr"`
	FixedReward          []string `bns:"fixed-reward;repeat:4;max:0" json:"fixed-reward" xml:"fixed-reward,attr"`
	FixedRewardCount     []int8 `bns:"fixed-reward-count;repeat:4;min:-128;max:127;default:0" json:"fixed-reward-count" xml:"fixed-reward-count,attr"`
	OptionalReward       []string `bns:"optional-reward;repeat:8;max:0" json:"optional-reward" xml:"optional-reward,attr"`
	OptionalRewardCount  []int8 `bns:"optional-reward-count;repeat:8;min:-128;max:127;default:0" json:"optional-reward-count" xml:"optional-reward-count,attr"`
}

// 指定表名
func (Randomstoredrawreward) TableName() string {
	return "RandomstoredrawrewardData.xml"
}

// 指定版本
func (Randomstoredrawreward) TableVersion() string {
	return "0.2"
}


// RandomstoredrawrewardRandomStoreNumber 枚举类型定义
type RandomstoredrawrewardRandomStoreNumber string

const (
	RandomstoredrawrewardRandomStoreNumber_INVALID_NUMBER RandomstoredrawrewardRandomStoreNumber = "invalid-number"
	RandomstoredrawrewardRandomStoreNumber_RANDOM_STORE_1 RandomstoredrawrewardRandomStoreNumber = "random-store-1"
	RandomstoredrawrewardRandomStoreNumber_RANDOM_STORE_2 RandomstoredrawrewardRandomStoreNumber = "random-store-2"
)

func (t *RandomstoredrawrewardRandomStoreNumber) UnmarshalText(text []byte) error {
	*t = RandomstoredrawrewardRandomStoreNumber(string(text))
	return nil
}

