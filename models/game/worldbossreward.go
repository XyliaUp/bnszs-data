package game

import (
	"bnszs-data/models"
)

// Worldbossreward 模型
type Worldbossreward struct {
	models.Record
	Id                                  int32 `bns:"id;key:true;required:true;min:1" json:"id" xml:"id,attr"`
	Alias                               string `bns:"alias;required:true;max:70" json:"alias" xml:"alias,attr"`
	Publisher                           WorldbossrewardPublisher `bns:"publisher;max:0;default:none" json:"publisher" xml:"publisher,attr"`
	GroupItem                           []string `bns:"group-item;repeat:30;max:0" json:"group-item" xml:"group-item,attr"`
	AuctionItem                         []string `bns:"auction-item;repeat:30;max:0" json:"auction-item" xml:"auction-item,attr"`
	AuctionPriceContributionRate        []int32 `bns:"auction-price-contribution-rate;repeat:20;default:0" json:"auction-price-contribution-rate" xml:"auction-price-contribution-rate,attr"`
	AuctionPriceContributionRankTop     []int32 `bns:"auction-price-contribution-rank-top;repeat:20;default:0" json:"auction-price-contribution-rank-top" xml:"auction-price-contribution-rank-top,attr"`
	AuctionPriceContributionRankBottom  []int32 `bns:"auction-price-contribution-rank-bottom;repeat:20;default:0" json:"auction-price-contribution-rank-bottom" xml:"auction-price-contribution-rank-bottom,attr"`
}

// 指定表名
func (Worldbossreward) TableName() string {
	return "WorldbossrewardData.xml"
}

// 指定版本
func (Worldbossreward) TableVersion() string {
	return "3.0"
}


// WorldbossrewardPublisher 枚举类型定义
type WorldbossrewardPublisher string

const (
	WorldbossrewardPublisher_NONE WorldbossrewardPublisher = "NONE"
	WorldbossrewardPublisher_NCK WorldbossrewardPublisher = "NCK"
	WorldbossrewardPublisher_NCA WorldbossrewardPublisher = "NCA"
	WorldbossrewardPublisher_NCJ WorldbossrewardPublisher = "NCJ"
	WorldbossrewardPublisher_NCT WorldbossrewardPublisher = "NCT"
	WorldbossrewardPublisher_INV WorldbossrewardPublisher = "INV"
	WorldbossrewardPublisher_TX WorldbossrewardPublisher = "TX"
	WorldbossrewardPublisher_NCK_NEO_GOLD WorldbossrewardPublisher = "NCK_NEO_GOLD"
)

func (t *WorldbossrewardPublisher) UnmarshalText(text []byte) error {
	*t = WorldbossrewardPublisher(string(text))
	return nil
}

