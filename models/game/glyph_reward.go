package game

import (
	"bnszs-data/models"
)

// GlyphReward 模型
type GlyphReward struct {
	models.Record
	Id                              int16 `bns:"id;key:true;required:true;min:1;max:30000" json:"id" xml:"id,attr"`
	Alias                           string `bns:"alias;required:true;max:70" json:"alias" xml:"alias,attr"`
	Publisher                       GlyphRewardPublisher `bns:"publisher;max:0;default:none" json:"publisher" xml:"publisher,attr"`
	Name                            string `bns:"name;max:0" json:"name" xml:"name,attr"`
	ShuffleRewardIcon               models.Icon `bns:"shuffle-reward-icon;max:32767" json:"shuffle-reward-icon" xml:"shuffle-reward-icon,attr"`
	ShuffleRewardTooltip            string `bns:"shuffle-reward-tooltip;max:0" json:"shuffle-reward-tooltip" xml:"shuffle-reward-tooltip,attr"`
	UpgradeRewardPreview            GlyphRewardUpgradeRewardPreview `bns:"upgrade-reward-preview;max:0;default:fixed-score" json:"upgrade-reward-preview" xml:"upgrade-reward-preview,attr"`
	UpgradeRewardWarningMessage     bool `bns:"upgrade-reward-warning-message;max:0;default:n" json:"upgrade-reward-warning-message" xml:"upgrade-reward-warning-message,attr"`
	RewardType                      GlyphRewardRewardType `bns:"reward-type;required:true;max:0" json:"reward-type" xml:"reward-type,attr"`
	Grade                           int8 `bns:"grade;min:1;max:9;default:1" json:"grade" xml:"grade,attr"`
	Color                           GlyphRewardColor `bns:"color;max:0;default:none" json:"color" xml:"color,attr"`
	GlyphType                       GlyphRewardGlyphType `bns:"glyph-type;max:0;default:none" json:"glyph-type" xml:"glyph-type,attr"`
	CostMoney                       int32 `bns:"cost-money;default:0" json:"cost-money" xml:"cost-money,attr"`
	CostItem                        []string `bns:"cost-item;repeat:4;max:0" json:"cost-item" xml:"cost-item,attr"`
	CostItemCount                   []int16 `bns:"cost-item-count;repeat:4;max:30000;default:0" json:"cost-item-count" xml:"cost-item-count,attr"`
	TierPickProbability             int8 `bns:"tier-pick-probability;max:100;default:100" json:"tier-pick-probability" xml:"tier-pick-probability,attr"`
	AdditionalGlyphPickProbability  int8 `bns:"additional-glyph-pick-probability;max:100;default:0" json:"additional-glyph-pick-probability" xml:"additional-glyph-pick-probability,attr"`
	GradeProbWeight                 []int16 `bns:"grade-prob-weight;repeat:9;max:10000;default:0" json:"grade-prob-weight" xml:"grade-prob-weight,attr"`
	GradeProbWeightTotal            int16 `bns:"grade-prob-weight-total;max:10000;default:0" json:"grade-prob-weight-total" xml:"grade-prob-weight-total,attr"`
	TierProbWeight                  []int16 `bns:"tier-prob-weight;repeat:8;max:10000;default:0" json:"tier-prob-weight" xml:"tier-prob-weight,attr"`
	TierProbWeightTotal             int16 `bns:"tier-prob-weight-total;max:10000;default:0" json:"tier-prob-weight-total" xml:"tier-prob-weight-total,attr"`
	ResultGlyphProbWeight           []int16 `bns:"result-glyph-prob-weight;repeat:30;max:10000;default:0" json:"result-glyph-prob-weight" xml:"result-glyph-prob-weight,attr"`
	ResultGlyphProbWeightTotal      int16 `bns:"result-glyph-prob-weight-total;max:10000;default:0" json:"result-glyph-prob-weight-total" xml:"result-glyph-prob-weight-total,attr"`
	ResultGlyph                     []string `bns:"result-glyph;repeat:30;max:0" json:"result-glyph" xml:"result-glyph,attr"`
	AdditionalGlyphProbWeight       []int16 `bns:"additional-glyph-prob-weight;repeat:10;max:10000;default:0" json:"additional-glyph-prob-weight" xml:"additional-glyph-prob-weight,attr"`
	AdditionalGlyphProbWeightTotal  int16 `bns:"additional-glyph-prob-weight-total;max:10000;default:0" json:"additional-glyph-prob-weight-total" xml:"additional-glyph-prob-weight-total,attr"`
	AdditionalGlyph                 []string `bns:"additional-glyph;repeat:10;max:0" json:"additional-glyph" xml:"additional-glyph,attr"`
	CostGroupId                     []int16 `bns:"cost-group-id;repeat:8;max:10000;default:0" json:"cost-group-id" xml:"cost-group-id,attr"`
	ResultGroupId                   []int16 `bns:"result-group-id;repeat:8;max:10000;default:0" json:"result-group-id" xml:"result-group-id,attr"`
	GroupProbWeight                 []int16 `bns:"group-prob-weight;repeat:8;max:10000;default:0" json:"group-prob-weight" xml:"group-prob-weight,attr"`
	GroupProbWeightTotal            int16 `bns:"group-prob-weight-total;max:10000;default:0" json:"group-prob-weight-total" xml:"group-prob-weight-total,attr"`
	MileageWeight                   int32 `bns:"mileage-weight;max:100000000;default:0" json:"mileage-weight" xml:"mileage-weight,attr"`
}

// 指定表名
func (GlyphReward) TableName() string {
	return "GlyphRewardData.xml"
}

// 指定版本
func (GlyphReward) TableVersion() string {
	return "7.0"
}


// GlyphRewardPublisher 枚举类型定义
type GlyphRewardPublisher string

const (
	GlyphRewardPublisher_NONE GlyphRewardPublisher = "NONE"
	GlyphRewardPublisher_NCK GlyphRewardPublisher = "NCK"
	GlyphRewardPublisher_NCA GlyphRewardPublisher = "NCA"
	GlyphRewardPublisher_NCJ GlyphRewardPublisher = "NCJ"
	GlyphRewardPublisher_NCT GlyphRewardPublisher = "NCT"
	GlyphRewardPublisher_INV GlyphRewardPublisher = "INV"
	GlyphRewardPublisher_TX GlyphRewardPublisher = "TX"
	GlyphRewardPublisher_NCK_NEO_GOLD GlyphRewardPublisher = "NCK_NEO_GOLD"
)

func (t *GlyphRewardPublisher) UnmarshalText(text []byte) error {
	*t = GlyphRewardPublisher(string(text))
	return nil
}


// GlyphRewardUpgradeRewardPreview 枚举类型定义
type GlyphRewardUpgradeRewardPreview string

const (
	GlyphRewardUpgradeRewardPreview_FIXED_SCORE GlyphRewardUpgradeRewardPreview = "fixed-score"
	GlyphRewardUpgradeRewardPreview_RANDOM_SCORE GlyphRewardUpgradeRewardPreview = "random-score"
)

func (t *GlyphRewardUpgradeRewardPreview) UnmarshalText(text []byte) error {
	*t = GlyphRewardUpgradeRewardPreview(string(text))
	return nil
}


// GlyphRewardRewardType 枚举类型定义
type GlyphRewardRewardType string

const (
	GlyphRewardRewardType_ACQUIRE GlyphRewardRewardType = "acquire"
	GlyphRewardRewardType_UPGRADE GlyphRewardRewardType = "upgrade"
	GlyphRewardRewardType_SHUFFLE GlyphRewardRewardType = "shuffle"
)

func (t *GlyphRewardRewardType) UnmarshalText(text []byte) error {
	*t = GlyphRewardRewardType(string(text))
	return nil
}


// GlyphRewardColor 枚举类型定义
type GlyphRewardColor string

const (
	GlyphRewardColor_NONE GlyphRewardColor = "none"
	GlyphRewardColor_RED GlyphRewardColor = "red"
	GlyphRewardColor_YELLOW GlyphRewardColor = "yellow"
	GlyphRewardColor_BLUE GlyphRewardColor = "blue"
)

func (t *GlyphRewardColor) UnmarshalText(text []byte) error {
	*t = GlyphRewardColor(string(text))
	return nil
}


// GlyphRewardGlyphType 枚举类型定义
type GlyphRewardGlyphType string

const (
	GlyphRewardGlyphType_NONE GlyphRewardGlyphType = "none"
	GlyphRewardGlyphType_NORMAL GlyphRewardGlyphType = "normal"
	GlyphRewardGlyphType_SPECIAL GlyphRewardGlyphType = "special"
	GlyphRewardGlyphType_MATERIAL GlyphRewardGlyphType = "material"
)

func (t *GlyphRewardGlyphType) UnmarshalText(text []byte) error {
	*t = GlyphRewardGlyphType(string(text))
	return nil
}

