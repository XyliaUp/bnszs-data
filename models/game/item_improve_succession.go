package game

import (
	"bnszs-data/models"
)

// ItemImproveSuccession 模型
type ItemImproveSuccession struct {
	models.Record
	Id                          int32 `bns:"id;key:true;required:true;min:1" json:"id" xml:"id,attr"`
	Alias                       string `bns:"alias;required:true;max:70" json:"alias" xml:"alias,attr"`
	Publisher                   ItemImproveSuccessionPublisher `bns:"publisher;max:0;default:none" json:"publisher" xml:"publisher,attr"`
	SuccessionType              ItemImproveSuccessionSuccessionType `bns:"succession-type;max:0;default:default" json:"succession-type" xml:"succession-type,attr"`
	SeedImproveId               int32 `bns:"seed-improve-id;required:true;min:1" json:"seed-improve-id" xml:"seed-improve-id,attr"`
	SeedImproveLevel            int8 `bns:"seed-improve-level;required:true;max:127" json:"seed-improve-level" xml:"seed-improve-level,attr"`
	ResultImproveId             int32 `bns:"result-improve-id;required:true;min:1" json:"result-improve-id" xml:"result-improve-id,attr"`
	ResultImproveLevel          int8 `bns:"result-improve-level;required:true;max:127" json:"result-improve-level" xml:"result-improve-level,attr"`
	FeedMainImproveId           int32 `bns:"feed-main-improve-id;default:0" json:"feed-main-improve-id" xml:"feed-main-improve-id,attr"`
	FeedMainImproveLevel        int8 `bns:"feed-main-improve-level;max:127;default:0" json:"feed-main-improve-level" xml:"feed-main-improve-level,attr"`
	FeedMainIngredient          string `bns:"feed-main-ingredient;max:0" json:"feed-main-ingredient" xml:"feed-main-ingredient,attr"`
	FeedMainIngredientCount     int16 `bns:"feed-main-ingredient-count;max:30000;default:0" json:"feed-main-ingredient-count" xml:"feed-main-ingredient-count,attr"`
	FeedSubIngredient           []string `bns:"feed-sub-ingredient;repeat:8;max:0" json:"feed-sub-ingredient" xml:"feed-sub-ingredient,attr"`
	FeedSubIngredientCount      []int16 `bns:"feed-sub-ingredient-count;repeat:8;max:30000;default:0" json:"feed-sub-ingredient-count" xml:"feed-sub-ingredient-count,attr"`
	CostMoney                   int32 `bns:"cost-money;default:0" json:"cost-money" xml:"cost-money,attr"`
	FeedSuccessionOptionStep    []int8 `bns:"feed-succession-option-step;repeat:5;max:5;default:0" json:"feed-succession-option-step" xml:"feed-succession-option-step,attr"`
	ResultSuccessionOptionStep  []int8 `bns:"result-succession-option-step;repeat:5;max:5;default:0" json:"result-succession-option-step" xml:"result-succession-option-step,attr"`
	SeedSuccessionOptionStep    []int8 `bns:"seed-succession-option-step;repeat:5;max:5;default:0" json:"seed-succession-option-step" xml:"seed-succession-option-step,attr"`
	KeepMainIngredientSpirit    bool `bns:"keep-main-ingredient-spirit;max:0;default:false" json:"keep-main-ingredient-spirit" xml:"keep-main-ingredient-spirit,attr"`
	ResultItemCandidate         []string `bns:"result-item-candidate;repeat:20;max:0" json:"result-item-candidate" xml:"result-item-candidate,attr"`
	KeepSeedIngredientSpirit    bool `bns:"keep-seed-ingredient-spirit;max:0;default:false" json:"keep-seed-ingredient-spirit" xml:"keep-seed-ingredient-spirit,attr"`
}

// 指定表名
func (ItemImproveSuccession) TableName() string {
	return "ItemImproveSuccessionData.xml"
}

// 指定版本
func (ItemImproveSuccession) TableVersion() string {
	return "4.0"
}


// ItemImproveSuccessionPublisher 枚举类型定义
type ItemImproveSuccessionPublisher string

const (
	ItemImproveSuccessionPublisher_NONE ItemImproveSuccessionPublisher = "NONE"
	ItemImproveSuccessionPublisher_NCK ItemImproveSuccessionPublisher = "NCK"
	ItemImproveSuccessionPublisher_NCA ItemImproveSuccessionPublisher = "NCA"
	ItemImproveSuccessionPublisher_NCJ ItemImproveSuccessionPublisher = "NCJ"
	ItemImproveSuccessionPublisher_NCT ItemImproveSuccessionPublisher = "NCT"
	ItemImproveSuccessionPublisher_INV ItemImproveSuccessionPublisher = "INV"
	ItemImproveSuccessionPublisher_TX ItemImproveSuccessionPublisher = "TX"
	ItemImproveSuccessionPublisher_NCK_NEO_GOLD ItemImproveSuccessionPublisher = "NCK_NEO_GOLD"
)

func (t *ItemImproveSuccessionPublisher) UnmarshalText(text []byte) error {
	*t = ItemImproveSuccessionPublisher(string(text))
	return nil
}


// ItemImproveSuccessionSuccessionType 枚举类型定义
type ItemImproveSuccessionSuccessionType string

const (
	ItemImproveSuccessionSuccessionType_DEFAULT ItemImproveSuccessionSuccessionType = "default"
	ItemImproveSuccessionSuccessionType_OPTION_SUCCESSION ItemImproveSuccessionSuccessionType = "option-succession"
)

func (t *ItemImproveSuccessionSuccessionType) UnmarshalText(text []byte) error {
	*t = ItemImproveSuccessionSuccessionType(string(text))
	return nil
}

