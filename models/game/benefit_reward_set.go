package game

import (
	"bnszs-data/models"
)

// BenefitRewardSet 模型
type BenefitRewardSet struct {
	models.Record
	Id           int16 `bns:"id;key:true;required:true;min:1001;max:2000" json:"id" xml:"id,attr"`
	Reward       BenefitRewardSetReward `bns:"reward;repeat:4;max:0;default:none" json:"reward" xml:"reward,attr"`
	RewardValue  []int32 `bns:"reward-value;repeat:4;max:1000;default:0" json:"reward-value" xml:"reward-value,attr"`
	Name2        string `bns:"name2;max:0" json:"name2" xml:"name2,attr"`
}

// 指定表名
func (BenefitRewardSet) TableName() string {
	return "BenefitRewardSetData.xml"
}

// 指定版本
func (BenefitRewardSet) TableVersion() string {
	return "0.2"
}


// BenefitRewardSetReward 枚举类型定义
type BenefitRewardSetReward string

const (
	BenefitRewardSetReward_NONE BenefitRewardSetReward = "none"
	BenefitRewardSetReward_COMBAT_EXP BenefitRewardSetReward = "combat-exp"
)

func (t *BenefitRewardSetReward) UnmarshalText(text []byte) error {
	*t = BenefitRewardSetReward(string(text))
	return nil
}

