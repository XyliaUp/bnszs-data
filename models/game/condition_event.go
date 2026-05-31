package game

import (
	"bnszs-data/models"
)

// ConditionEvent 模型
type ConditionEvent struct {
	models.Record
	Id                       int16 `bns:"id;key:true;required:true;min:1;max:30000" json:"id" xml:"id,attr"`
	Score                    int16 `bns:"score;key:true;required:true;min:1;max:800" json:"score" xml:"score,attr"`
	Alias                    string `bns:"alias;required:true;max:70" json:"alias" xml:"alias,attr"`
	Name                     string `bns:"name;max:0" json:"name" xml:"name,attr"`
	InstantEventRecycleTime  string `bns:"instant-event-recycle-time;max:600000;default:0" json:"instant-event-recycle-time" xml:"instant-event-recycle-time,attr"`
	TooltipText1             string `bns:"tooltip-text-1;max:0" json:"tooltip-text-1" xml:"tooltip-text-1,attr"`
	TooltipArgType1          ConditionEventTooltipArgType1 `bns:"tooltip-arg-type-1;repeat:4;max:0;default:none" json:"tooltip-arg-type-1" xml:"tooltip-arg-type-1,attr"`
	TooltipArg1              []int32 `bns:"tooltip-arg-1;repeat:4;min:-2147483647;default:0" json:"tooltip-arg-1" xml:"tooltip-arg-1,attr"`
	TooltipText2             string `bns:"tooltip-text-2;max:0" json:"tooltip-text-2" xml:"tooltip-text-2,attr"`
	TooltipArgType2          ConditionEventTooltipArgType2 `bns:"tooltip-arg-type-2;repeat:4;max:0;default:none" json:"tooltip-arg-type-2" xml:"tooltip-arg-type-2,attr"`
	TooltipArg2              []int32 `bns:"tooltip-arg-2;repeat:4;min:-2147483647;default:0" json:"tooltip-arg-2" xml:"tooltip-arg-2,attr"`
	TooltipText3             string `bns:"tooltip-text-3;max:0" json:"tooltip-text-3" xml:"tooltip-text-3,attr"`
	TooltipArgType3          ConditionEventTooltipArgType3 `bns:"tooltip-arg-type-3;repeat:4;max:0;default:none" json:"tooltip-arg-type-3" xml:"tooltip-arg-type-3,attr"`
	TooltipArg3              []int32 `bns:"tooltip-arg-3;repeat:4;min:-2147483647;default:0" json:"tooltip-arg-3" xml:"tooltip-arg-3,attr"`
	TooltipText4             string `bns:"tooltip-text-4;max:0" json:"tooltip-text-4" xml:"tooltip-text-4,attr"`
	TooltipArgType4          ConditionEventTooltipArgType4 `bns:"tooltip-arg-type-4;repeat:4;max:0;default:none" json:"tooltip-arg-type-4" xml:"tooltip-arg-type-4,attr"`
	TooltipArg4              []int32 `bns:"tooltip-arg-4;repeat:4;min:-2147483647;default:0" json:"tooltip-arg-4" xml:"tooltip-arg-4,attr"`
}

// 指定表名
func (ConditionEvent) TableName() string {
	return "ConditionEventData.xml"
}

// 指定版本
func (ConditionEvent) TableVersion() string {
	return "2.2"
}


// ConditionEventTooltipArgType1 枚举类型定义
type ConditionEventTooltipArgType1 string

const (
	ConditionEventTooltipArgType1_NONE ConditionEventTooltipArgType1 = "none"
	ConditionEventTooltipArgType1_TIME ConditionEventTooltipArgType1 = "time"
	ConditionEventTooltipArgType1_STACK_COUNT ConditionEventTooltipArgType1 = "stack-count"
	ConditionEventTooltipArgType1_PERCENT ConditionEventTooltipArgType1 = "percent"
	ConditionEventTooltipArgType1_COUNTER ConditionEventTooltipArgType1 = "counter"
	ConditionEventTooltipArgType1_DISTANCE ConditionEventTooltipArgType1 = "distance"
	ConditionEventTooltipArgType1_NUMBER ConditionEventTooltipArgType1 = "number"
)

func (t *ConditionEventTooltipArgType1) UnmarshalText(text []byte) error {
	*t = ConditionEventTooltipArgType1(string(text))
	return nil
}


// ConditionEventTooltipArgType2 枚举类型定义
type ConditionEventTooltipArgType2 string

const (
	ConditionEventTooltipArgType2_NONE ConditionEventTooltipArgType2 = "none"
	ConditionEventTooltipArgType2_TIME ConditionEventTooltipArgType2 = "time"
	ConditionEventTooltipArgType2_STACK_COUNT ConditionEventTooltipArgType2 = "stack-count"
	ConditionEventTooltipArgType2_PERCENT ConditionEventTooltipArgType2 = "percent"
	ConditionEventTooltipArgType2_COUNTER ConditionEventTooltipArgType2 = "counter"
	ConditionEventTooltipArgType2_DISTANCE ConditionEventTooltipArgType2 = "distance"
	ConditionEventTooltipArgType2_NUMBER ConditionEventTooltipArgType2 = "number"
)

func (t *ConditionEventTooltipArgType2) UnmarshalText(text []byte) error {
	*t = ConditionEventTooltipArgType2(string(text))
	return nil
}


// ConditionEventTooltipArgType3 枚举类型定义
type ConditionEventTooltipArgType3 string

const (
	ConditionEventTooltipArgType3_NONE ConditionEventTooltipArgType3 = "none"
	ConditionEventTooltipArgType3_TIME ConditionEventTooltipArgType3 = "time"
	ConditionEventTooltipArgType3_STACK_COUNT ConditionEventTooltipArgType3 = "stack-count"
	ConditionEventTooltipArgType3_PERCENT ConditionEventTooltipArgType3 = "percent"
	ConditionEventTooltipArgType3_COUNTER ConditionEventTooltipArgType3 = "counter"
	ConditionEventTooltipArgType3_DISTANCE ConditionEventTooltipArgType3 = "distance"
	ConditionEventTooltipArgType3_NUMBER ConditionEventTooltipArgType3 = "number"
)

func (t *ConditionEventTooltipArgType3) UnmarshalText(text []byte) error {
	*t = ConditionEventTooltipArgType3(string(text))
	return nil
}


// ConditionEventTooltipArgType4 枚举类型定义
type ConditionEventTooltipArgType4 string

const (
	ConditionEventTooltipArgType4_NONE ConditionEventTooltipArgType4 = "none"
	ConditionEventTooltipArgType4_TIME ConditionEventTooltipArgType4 = "time"
	ConditionEventTooltipArgType4_STACK_COUNT ConditionEventTooltipArgType4 = "stack-count"
	ConditionEventTooltipArgType4_PERCENT ConditionEventTooltipArgType4 = "percent"
	ConditionEventTooltipArgType4_COUNTER ConditionEventTooltipArgType4 = "counter"
	ConditionEventTooltipArgType4_DISTANCE ConditionEventTooltipArgType4 = "distance"
	ConditionEventTooltipArgType4_NUMBER ConditionEventTooltipArgType4 = "number"
)

func (t *ConditionEventTooltipArgType4) UnmarshalText(text []byte) error {
	*t = ConditionEventTooltipArgType4(string(text))
	return nil
}

