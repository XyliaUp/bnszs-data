package game

import (
	"bnszs-data/models"
)

// Contributionreward 模型
type Contributionreward struct {
	models.Record
	Alias             string `bns:"alias;required:true;max:70" json:"alias" xml:"alias,attr"`
	ContributionType  ContributionrewardContributionType `bns:"contribution-type;max:0;default:normal" json:"contribution-type" xml:"contribution-type,attr"`
	MinimumGroupItem  string `bns:"minimum-group-item;max:0" json:"minimum-group-item" xml:"minimum-group-item,attr"`
}

// 指定表名
func (Contributionreward) TableName() string {
	return "ContributionrewardData.xml"
}

// 指定版本
func (Contributionreward) TableVersion() string {
	return "0.13"
}


// ContributionrewardContributionType 枚举类型定义
type ContributionrewardContributionType string

const (
	ContributionrewardContributionType_NORMAL ContributionrewardContributionType = "normal"
	ContributionrewardContributionType_FACTION ContributionrewardContributionType = "faction"
	ContributionrewardContributionType_GUILD ContributionrewardContributionType = "guild"
	ContributionrewardContributionType_PROBABILITY ContributionrewardContributionType = "probability"
)

func (t *ContributionrewardContributionType) UnmarshalText(text []byte) error {
	*t = ContributionrewardContributionType(string(text))
	return nil
}

