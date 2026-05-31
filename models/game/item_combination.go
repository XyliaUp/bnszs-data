package game

import (
	"bnszs-data/models"
)

// ItemCombination 模型
type ItemCombination struct {
	models.Record
	Id                        int32 `bns:"id;key:true;required:true;min:1" json:"id" xml:"id,attr"`
	Alias                     string `bns:"alias;required:true;max:70" json:"alias" xml:"alias,attr"`
	ItemType                  ItemCombinationItemType `bns:"item-type;max:0;default:none" json:"item-type" xml:"item-type,attr"`
	Count                     int32 `bns:"count;default:0" json:"count" xml:"count,attr"`
	MaterialGroup             string `bns:"material-group;max:0" json:"material-group" xml:"material-group,attr"`
	MaterialGroupName         string `bns:"material-group-name;max:0" json:"material-group-name" xml:"material-group-name,attr"`
	GreatSuccessProbability   int16 `bns:"great-success-probability;max:10000;default:0" json:"great-success-probability" xml:"great-success-probability,attr"`
	GreatSuccessItemGroup     string `bns:"great-success-item-group;max:0" json:"great-success-item-group" xml:"great-success-item-group,attr"`
	SuccessProbability        int16 `bns:"success-probability;max:10000;default:0" json:"success-probability" xml:"success-probability,attr"`
	SuccessItemGroup          string `bns:"success-item-group;max:0" json:"success-item-group" xml:"success-item-group,attr"`
	FailProbability           int16 `bns:"fail-probability;max:10000;default:0" json:"fail-probability" xml:"fail-probability,attr"`
	FailItemGroup             string `bns:"fail-item-group;max:0" json:"fail-item-group" xml:"fail-item-group,attr"`
	BigFailProbability        int16 `bns:"big-fail-probability;max:10000;default:0" json:"big-fail-probability" xml:"big-fail-probability,attr"`
	BigFailItemGroup          string `bns:"big-fail-item-group;max:0" json:"big-fail-item-group" xml:"big-fail-item-group,attr"`
	ItemCombinationCostGroup  string `bns:"item-combination-cost-group;max:0" json:"item-combination-cost-group" xml:"item-combination-cost-group,attr"`
	RewardGroupName           string `bns:"reward-group-name;max:0" json:"reward-group-name" xml:"reward-group-name,attr"`
	MileageWeight             int32 `bns:"mileage-weight;max:100000000;default:0" json:"mileage-weight" xml:"mileage-weight,attr"`
}

// 指定表名
func (ItemCombination) TableName() string {
	return "ItemCombinationData.xml"
}

// 指定版本
func (ItemCombination) TableVersion() string {
	return "3.0"
}


// ItemCombinationItemType 枚举类型定义
type ItemCombinationItemType string

const (
	ItemCombinationItemType_NONE ItemCombinationItemType = "none"
	ItemCombinationItemType_STAR_GEM ItemCombinationItemType = "star-gem"
	ItemCombinationItemType_WORLD_ACCOUNT_CARD ItemCombinationItemType = "world-account-card"
)

func (t *ItemCombinationItemType) UnmarshalText(text []byte) error {
	*t = ItemCombinationItemType(string(text))
	return nil
}

