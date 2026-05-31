package game

import (
	"bnszs-data/models"
)

// RandomboxPreview 模型
type RandomboxPreview struct {
	models.Record
	Alias                  string `bns:"alias;required:true;max:70" json:"alias" xml:"alias,attr"`
	FixedItem              []string `bns:"fixed-item;repeat:8;max:0" json:"fixed-item" xml:"fixed-item,attr"`
	FixedItemCondition     RandomboxPreviewFixedItemCondition `bns:"fixed-item-condition;repeat:8;max:0;default:none" json:"fixed-item-condition" xml:"fixed-item-condition,attr"`
	SelectedItem           []string `bns:"selected-item;repeat:20;max:0" json:"selected-item" xml:"selected-item,attr"`
	SelectedItemCondition  RandomboxPreviewSelectedItemCondition `bns:"selected-item-condition;repeat:20;max:0;default:none" json:"selected-item-condition" xml:"selected-item-condition,attr"`
	RandomItem             []string `bns:"random-item;repeat:20;max:0" json:"random-item" xml:"random-item,attr"`
	RandomItemCondition    RandomboxPreviewRandomItemCondition `bns:"random-item-condition;repeat:20;max:0;default:none" json:"random-item-condition" xml:"random-item-condition,attr"`
	Description            string `bns:"description;max:0" json:"description" xml:"description,attr"`
}

// 指定表名
func (RandomboxPreview) TableName() string {
	return "RandomboxPreviewData.xml"
}

// 指定版本
func (RandomboxPreview) TableVersion() string {
	return "0.5"
}


// RandomboxPreviewFixedItemCondition 枚举类型定义
type RandomboxPreviewFixedItemCondition string

const (
	RandomboxPreviewFixedItemCondition_NONE RandomboxPreviewFixedItemCondition = "none"
	RandomboxPreviewFixedItemCondition_VARIATION_1 RandomboxPreviewFixedItemCondition = "variation-1"
	RandomboxPreviewFixedItemCondition_VARIATION_2 RandomboxPreviewFixedItemCondition = "variation-2"
	RandomboxPreviewFixedItemCondition_VARIATION_3 RandomboxPreviewFixedItemCondition = "variation-3"
	RandomboxPreviewFixedItemCondition_VARIATION_4 RandomboxPreviewFixedItemCondition = "variation-4"
	RandomboxPreviewFixedItemCondition_VARIATION_5 RandomboxPreviewFixedItemCondition = "variation-5"
	RandomboxPreviewFixedItemCondition_VARIATION_6 RandomboxPreviewFixedItemCondition = "variation-6"
	RandomboxPreviewFixedItemCondition_VARIATION_7 RandomboxPreviewFixedItemCondition = "variation-7"
	RandomboxPreviewFixedItemCondition_VARIATION_8 RandomboxPreviewFixedItemCondition = "variation-8"
	RandomboxPreviewFixedItemCondition_JUMP RandomboxPreviewFixedItemCondition = "jump"
	RandomboxPreviewFixedItemCondition_CHANGE_GROUP RandomboxPreviewFixedItemCondition = "change-group"
	RandomboxPreviewFixedItemCondition_EXCHANGE RandomboxPreviewFixedItemCondition = "exchange"
	RandomboxPreviewFixedItemCondition_BLACK_SKY RandomboxPreviewFixedItemCondition = "black-sky"
	RandomboxPreviewFixedItemCondition_DOWN RandomboxPreviewFixedItemCondition = "down"
	RandomboxPreviewFixedItemCondition_HIDE_LINE RandomboxPreviewFixedItemCondition = "hide-line"
	RandomboxPreviewFixedItemCondition_HIDE_LINE_AND_TOOLTIP RandomboxPreviewFixedItemCondition = "hide-line-and-tooltip"
	RandomboxPreviewFixedItemCondition_HIDE_TOOLTIP RandomboxPreviewFixedItemCondition = "hide-tooltip"
)

func (t *RandomboxPreviewFixedItemCondition) UnmarshalText(text []byte) error {
	*t = RandomboxPreviewFixedItemCondition(string(text))
	return nil
}


// RandomboxPreviewSelectedItemCondition 枚举类型定义
type RandomboxPreviewSelectedItemCondition string

const (
	RandomboxPreviewSelectedItemCondition_NONE RandomboxPreviewSelectedItemCondition = "none"
	RandomboxPreviewSelectedItemCondition_VARIATION_1 RandomboxPreviewSelectedItemCondition = "variation-1"
	RandomboxPreviewSelectedItemCondition_VARIATION_2 RandomboxPreviewSelectedItemCondition = "variation-2"
	RandomboxPreviewSelectedItemCondition_VARIATION_3 RandomboxPreviewSelectedItemCondition = "variation-3"
	RandomboxPreviewSelectedItemCondition_VARIATION_4 RandomboxPreviewSelectedItemCondition = "variation-4"
	RandomboxPreviewSelectedItemCondition_VARIATION_5 RandomboxPreviewSelectedItemCondition = "variation-5"
	RandomboxPreviewSelectedItemCondition_VARIATION_6 RandomboxPreviewSelectedItemCondition = "variation-6"
	RandomboxPreviewSelectedItemCondition_VARIATION_7 RandomboxPreviewSelectedItemCondition = "variation-7"
	RandomboxPreviewSelectedItemCondition_VARIATION_8 RandomboxPreviewSelectedItemCondition = "variation-8"
	RandomboxPreviewSelectedItemCondition_JUMP RandomboxPreviewSelectedItemCondition = "jump"
	RandomboxPreviewSelectedItemCondition_CHANGE_GROUP RandomboxPreviewSelectedItemCondition = "change-group"
	RandomboxPreviewSelectedItemCondition_EXCHANGE RandomboxPreviewSelectedItemCondition = "exchange"
	RandomboxPreviewSelectedItemCondition_BLACK_SKY RandomboxPreviewSelectedItemCondition = "black-sky"
	RandomboxPreviewSelectedItemCondition_DOWN RandomboxPreviewSelectedItemCondition = "down"
	RandomboxPreviewSelectedItemCondition_HIDE_LINE RandomboxPreviewSelectedItemCondition = "hide-line"
	RandomboxPreviewSelectedItemCondition_HIDE_LINE_AND_TOOLTIP RandomboxPreviewSelectedItemCondition = "hide-line-and-tooltip"
	RandomboxPreviewSelectedItemCondition_HIDE_TOOLTIP RandomboxPreviewSelectedItemCondition = "hide-tooltip"
)

func (t *RandomboxPreviewSelectedItemCondition) UnmarshalText(text []byte) error {
	*t = RandomboxPreviewSelectedItemCondition(string(text))
	return nil
}


// RandomboxPreviewRandomItemCondition 枚举类型定义
type RandomboxPreviewRandomItemCondition string

const (
	RandomboxPreviewRandomItemCondition_NONE RandomboxPreviewRandomItemCondition = "none"
	RandomboxPreviewRandomItemCondition_VARIATION_1 RandomboxPreviewRandomItemCondition = "variation-1"
	RandomboxPreviewRandomItemCondition_VARIATION_2 RandomboxPreviewRandomItemCondition = "variation-2"
	RandomboxPreviewRandomItemCondition_VARIATION_3 RandomboxPreviewRandomItemCondition = "variation-3"
	RandomboxPreviewRandomItemCondition_VARIATION_4 RandomboxPreviewRandomItemCondition = "variation-4"
	RandomboxPreviewRandomItemCondition_VARIATION_5 RandomboxPreviewRandomItemCondition = "variation-5"
	RandomboxPreviewRandomItemCondition_VARIATION_6 RandomboxPreviewRandomItemCondition = "variation-6"
	RandomboxPreviewRandomItemCondition_VARIATION_7 RandomboxPreviewRandomItemCondition = "variation-7"
	RandomboxPreviewRandomItemCondition_VARIATION_8 RandomboxPreviewRandomItemCondition = "variation-8"
	RandomboxPreviewRandomItemCondition_JUMP RandomboxPreviewRandomItemCondition = "jump"
	RandomboxPreviewRandomItemCondition_CHANGE_GROUP RandomboxPreviewRandomItemCondition = "change-group"
	RandomboxPreviewRandomItemCondition_EXCHANGE RandomboxPreviewRandomItemCondition = "exchange"
	RandomboxPreviewRandomItemCondition_BLACK_SKY RandomboxPreviewRandomItemCondition = "black-sky"
	RandomboxPreviewRandomItemCondition_DOWN RandomboxPreviewRandomItemCondition = "down"
	RandomboxPreviewRandomItemCondition_HIDE_LINE RandomboxPreviewRandomItemCondition = "hide-line"
	RandomboxPreviewRandomItemCondition_HIDE_LINE_AND_TOOLTIP RandomboxPreviewRandomItemCondition = "hide-line-and-tooltip"
	RandomboxPreviewRandomItemCondition_HIDE_TOOLTIP RandomboxPreviewRandomItemCondition = "hide-tooltip"
)

func (t *RandomboxPreviewRandomItemCondition) UnmarshalText(text []byte) error {
	*t = RandomboxPreviewRandomItemCondition(string(text))
	return nil
}

