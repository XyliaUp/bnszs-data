package game

import (
	"bnszs-data/models"
)

// Weeklytimetable 模型
type Weeklytimetable struct {
	models.Record
	Alias         string `bns:"alias;required:true;max:70" json:"alias" xml:"alias,attr"`
	Publisher     WeeklytimetablePublisher `bns:"publisher;max:0;default:none" json:"publisher" xml:"publisher,attr"`
	Enable        bool `bns:"enable;required:true;max:0" json:"enable" xml:"enable,attr"`
	SunStartHour  []int8 `bns:"sun-start-hour;repeat:12;min:-1;max:23;default:-1" json:"sun-start-hour" xml:"sun-start-hour,attr"`
	SunEndHour    []int8 `bns:"sun-end-hour;repeat:12;min:-1;max:30;default:-1" json:"sun-end-hour" xml:"sun-end-hour,attr"`
	MonStartHour  []int8 `bns:"mon-start-hour;repeat:12;min:-1;max:23;default:-1" json:"mon-start-hour" xml:"mon-start-hour,attr"`
	MonEndHour    []int8 `bns:"mon-end-hour;repeat:12;min:-1;max:30;default:-1" json:"mon-end-hour" xml:"mon-end-hour,attr"`
	TueStartHour  []int8 `bns:"tue-start-hour;repeat:12;min:-1;max:23;default:-1" json:"tue-start-hour" xml:"tue-start-hour,attr"`
	TueEndHour    []int8 `bns:"tue-end-hour;repeat:12;min:-1;max:30;default:-1" json:"tue-end-hour" xml:"tue-end-hour,attr"`
	WedStartHour  []int8 `bns:"wed-start-hour;repeat:12;min:-1;max:23;default:-1" json:"wed-start-hour" xml:"wed-start-hour,attr"`
	WedEndHour    []int8 `bns:"wed-end-hour;repeat:12;min:-1;max:30;default:-1" json:"wed-end-hour" xml:"wed-end-hour,attr"`
	ThuStartHour  []int8 `bns:"thu-start-hour;repeat:12;min:-1;max:23;default:-1" json:"thu-start-hour" xml:"thu-start-hour,attr"`
	ThuEndHour    []int8 `bns:"thu-end-hour;repeat:12;min:-1;max:30;default:-1" json:"thu-end-hour" xml:"thu-end-hour,attr"`
	FriStartHour  []int8 `bns:"fri-start-hour;repeat:12;min:-1;max:23;default:-1" json:"fri-start-hour" xml:"fri-start-hour,attr"`
	FriEndHour    []int8 `bns:"fri-end-hour;repeat:12;min:-1;max:30;default:-1" json:"fri-end-hour" xml:"fri-end-hour,attr"`
	SatStartHour  []int8 `bns:"sat-start-hour;repeat:12;min:-1;max:23;default:-1" json:"sat-start-hour" xml:"sat-start-hour,attr"`
	SatEndHour    []int8 `bns:"sat-end-hour;repeat:12;min:-1;max:30;default:-1" json:"sat-end-hour" xml:"sat-end-hour,attr"`
	StartMinute   int8 `bns:"start-minute;min:-1;max:59;default:-1" json:"start-minute" xml:"start-minute,attr"`
	EndMinute     int8 `bns:"end-minute;min:-1;max:59;default:-1" json:"end-minute" xml:"end-minute,attr"`
}

// 指定表名
func (Weeklytimetable) TableName() string {
	return "WeeklytimetableData.xml"
}

// 指定版本
func (Weeklytimetable) TableVersion() string {
	return "1.0"
}


// WeeklytimetablePublisher 枚举类型定义
type WeeklytimetablePublisher string

const (
	WeeklytimetablePublisher_NONE WeeklytimetablePublisher = "NONE"
	WeeklytimetablePublisher_NCK WeeklytimetablePublisher = "NCK"
	WeeklytimetablePublisher_NCA WeeklytimetablePublisher = "NCA"
	WeeklytimetablePublisher_NCJ WeeklytimetablePublisher = "NCJ"
	WeeklytimetablePublisher_NCT WeeklytimetablePublisher = "NCT"
	WeeklytimetablePublisher_INV WeeklytimetablePublisher = "INV"
	WeeklytimetablePublisher_TX WeeklytimetablePublisher = "TX"
	WeeklytimetablePublisher_NCK_NEO_GOLD WeeklytimetablePublisher = "NCK_NEO_GOLD"
)

func (t *WeeklytimetablePublisher) UnmarshalText(text []byte) error {
	*t = WeeklytimetablePublisher(string(text))
	return nil
}

