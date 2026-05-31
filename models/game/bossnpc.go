package game

import (
	"bnszs-data/models"
)

// Bossnpc 模型
type Bossnpc struct {
	models.Record
	Alias                         string `bns:"alias;required:true;max:70" json:"alias" xml:"alias,attr"`
	SpPoint                       []int16 `bns:"sp-point;repeat:3;max:32767;default:0" json:"sp-point" xml:"sp-point,attr"`
	SpShow                        []string `bns:"sp-show;repeat:3;max:256" json:"sp-show" xml:"sp-show,attr"`
	ImmuneBreakerDisabaleShow     string `bns:"immune-breaker-disabale-show;max:256" json:"immune-breaker-disabale-show" xml:"immune-breaker-disabale-show,attr"`
	BerserkSequenceInvokeTime     string `bns:"berserk-sequence-invoke-time;max:1800000;default:0" json:"berserk-sequence-invoke-time" xml:"berserk-sequence-invoke-time,attr"`
	DifficultyTypeModify          string `bns:"difficulty-type-modify;max:0" json:"difficulty-type-modify" xml:"difficulty-type-modify,attr"`
	UseSecondGauge                bool `bns:"use-second-gauge;max:0;default:false" json:"use-second-gauge" xml:"use-second-gauge,attr"`
	DefaultGp                     int16 `bns:"default-gp;min:-1000;max:1000;default:0" json:"default-gp" xml:"default-gp,attr"`
	GpSection                     []int16 `bns:"gp-section;repeat:11;min:-1000;max:1000;default:0" json:"gp-section" xml:"gp-section,attr"`
	GpSectionCnt                  int8 `bns:"gp-section-cnt;min:3;max:11;default:3" json:"gp-section-cnt" xml:"gp-section-cnt,attr"`
	UiStyle                       BossnpcUiStyle `bns:"ui-style;max:0;default:none" json:"ui-style" xml:"ui-style,attr"`
	UiTooltip                     string `bns:"ui-tooltip;max:0" json:"ui-tooltip" xml:"ui-tooltip,attr"`
	UiDoubleSidedLeftImageset     string `bns:"ui-double-sided-left-imageset;max:256" json:"ui-double-sided-left-imageset" xml:"ui-double-sided-left-imageset,attr"`
	UiDoubleSidedRightImageset    string `bns:"ui-double-sided-right-imageset;max:256" json:"ui-double-sided-right-imageset" xml:"ui-double-sided-right-imageset,attr"`
	UiDoubleSidedLeftColorR       int16 `bns:"ui-double-sided-left-color-r;max:256;default:0" json:"ui-double-sided-left-color-r" xml:"ui-double-sided-left-color-r,attr"`
	UiDoubleSidedLeftColorG       int16 `bns:"ui-double-sided-left-color-g;max:256;default:0" json:"ui-double-sided-left-color-g" xml:"ui-double-sided-left-color-g,attr"`
	UiDoubleSidedLeftColorB       int16 `bns:"ui-double-sided-left-color-b;max:256;default:0" json:"ui-double-sided-left-color-b" xml:"ui-double-sided-left-color-b,attr"`
	UiDoubleSidedLeftColorA       int16 `bns:"ui-double-sided-left-color-a;max:256;default:0" json:"ui-double-sided-left-color-a" xml:"ui-double-sided-left-color-a,attr"`
	UiDoubleSidedRightColorR      int16 `bns:"ui-double-sided-right-color-r;max:256;default:0" json:"ui-double-sided-right-color-r" xml:"ui-double-sided-right-color-r,attr"`
	UiDoubleSidedRightColorG      int16 `bns:"ui-double-sided-right-color-g;max:256;default:0" json:"ui-double-sided-right-color-g" xml:"ui-double-sided-right-color-g,attr"`
	UiDoubleSidedRightColorB      int16 `bns:"ui-double-sided-right-color-b;max:256;default:0" json:"ui-double-sided-right-color-b" xml:"ui-double-sided-right-color-b,attr"`
	UiDoubleSidedRightColorA      int16 `bns:"ui-double-sided-right-color-a;max:256;default:0" json:"ui-double-sided-right-color-a" xml:"ui-double-sided-right-color-a,attr"`
	UiFuryColorR                  []int16 `bns:"ui-fury-color-r;repeat:3;max:256;default:0" json:"ui-fury-color-r" xml:"ui-fury-color-r,attr"`
	UiFuryColorG                  []int16 `bns:"ui-fury-color-g;repeat:3;max:256;default:0" json:"ui-fury-color-g" xml:"ui-fury-color-g,attr"`
	UiFuryColorB                  []int16 `bns:"ui-fury-color-b;repeat:3;max:256;default:0" json:"ui-fury-color-b" xml:"ui-fury-color-b,attr"`
	UiFuryColorA                  []int16 `bns:"ui-fury-color-a;repeat:3;max:256;default:0" json:"ui-fury-color-a" xml:"ui-fury-color-a,attr"`
	UseBreak                      bool `bns:"use-break;max:0;default:false" json:"use-break" xml:"use-break,attr"`
	BreakGaugeLimit               int16 `bns:"break-gauge-limit;min:1;max:10000;default:1" json:"break-gauge-limit" xml:"break-gauge-limit,attr"`
	BreakGaugeLimitIncreaseValue  int16 `bns:"break-gauge-limit-increase-value;max:10000;default:0" json:"break-gauge-limit-increase-value" xml:"break-gauge-limit-increase-value,attr"`
	MaxBreakCount                 int8 `bns:"max-break-count;min:1;max:10;default:5" json:"max-break-count" xml:"max-break-count,attr"`
}

// 指定表名
func (Bossnpc) TableName() string {
	return "BossnpcData.xml"
}

// 指定版本
func (Bossnpc) TableVersion() string {
	return "3.0"
}


// BossnpcUiStyle 枚举类型定义
type BossnpcUiStyle string

const (
	BossnpcUiStyle_NONE BossnpcUiStyle = "none"
	BossnpcUiStyle_FURY BossnpcUiStyle = "fury"
	BossnpcUiStyle_ABSORB_LEVEL BossnpcUiStyle = "absorb-level"
	BossnpcUiStyle_DOUBLE_SIDED BossnpcUiStyle = "double-sided"
)

func (t *BossnpcUiStyle) UnmarshalText(text []byte) error {
	*t = BossnpcUiStyle(string(text))
	return nil
}

