package game

import (
	"bnszs-data/models"
)

// EnergyPointReward 模型
type EnergyPointReward struct {
	models.Record
	Id                  int8 `bns:"id;key:true;required:true;min:1;max:8" json:"id" xml:"id,attr"`
	RequireEnergyPoint  int32 `bns:"require-energy-point;required:true;min:1;max:2000000" json:"require-energy-point" xml:"require-energy-point,attr"`
	MaxAcquireCount     int16 `bns:"max-acquire-count;required:true;min:1;max:700" json:"max-acquire-count" xml:"max-acquire-count,attr"`
	RewardType          EnergyPointRewardRewardType `bns:"reward-type;required:true;max:0" json:"reward-type" xml:"reward-type,attr"`
	Exp                 int64 `bns:"exp;required:true;min:1;max:9223372036854775807" json:"exp" xml:"exp,attr"`
	MoneyMin            int32 `bns:"money-min;default:0" json:"money-min" xml:"money-min,attr"`
	MoneyMax            int32 `bns:"money-max;default:0" json:"money-max" xml:"money-max,attr"`
	Item                []string `bns:"item;repeat:8;max:0" json:"item" xml:"item,attr"`
	ItemCount           []int16 `bns:"item-count;repeat:8;max:100;default:0" json:"item-count" xml:"item-count,attr"`
	ItemTotalWeight     int32 `bns:"item-total-weight;min:-2147483647" json:"item-total-weight" xml:"item-total-weight,attr"`
	Icon                models.Icon `bns:"icon;max:32767" json:"icon" xml:"icon,attr"`
	Name                string `bns:"name;required:true;max:0" json:"name" xml:"name,attr"`
}

// 指定表名
func (EnergyPointReward) TableName() string {
	return "EnergyPointRewardData.xml"
}

// 指定版本
func (EnergyPointReward) TableVersion() string {
	return "0.3"
}


// EnergyPointRewardRewardType 枚举类型定义
type EnergyPointRewardRewardType string

const (
	EnergyPointRewardRewardType_NONE EnergyPointRewardRewardType = "none"
	EnergyPointRewardRewardType_EXP EnergyPointRewardRewardType = "exp"
	EnergyPointRewardRewardType_MONEY EnergyPointRewardRewardType = "money"
	EnergyPointRewardRewardType_ITEM EnergyPointRewardRewardType = "item"
)

func (t *EnergyPointRewardRewardType) UnmarshalText(text []byte) error {
	*t = EnergyPointRewardRewardType(string(text))
	return nil
}

