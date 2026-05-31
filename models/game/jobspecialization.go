package game

import (
	"bnszs-data/models"
)

// Jobspecialization 模型
type Jobspecialization struct {
	models.Record
	Job                           models.JobSeq `bns:"job;key:true;required:true;max:0" json:"job" xml:"job,attr"`
	Specialization                models.PropSeq `bns:"specialization;key:true;required:true;max:0" json:"specialization" xml:"specialization,attr"`
	JobSpecializationIcon         string `bns:"job-specialization-icon;max:256" json:"job-specialization-icon" xml:"job-specialization-icon,attr"`
	JobSpecializationIconOverlay  string `bns:"job-specialization-icon-overlay;max:256" json:"job-specialization-icon-overlay" xml:"job-specialization-icon-overlay,attr"`
	JobSpecializationName         string `bns:"job-specialization-name;max:0" json:"job-specialization-name" xml:"job-specialization-name,attr"`
	JobSpecializationDesc         string `bns:"job-specialization-desc;max:0" json:"job-specialization-desc" xml:"job-specialization-desc,attr"`
	SortOrder                     int8 `bns:"sort-order;min:1;max:3;default:1" json:"sort-order" xml:"sort-order,attr"`
	LobbyChartValueMelee          int16 `bns:"lobby-chart-value-melee;max:100;default:0" json:"lobby-chart-value-melee" xml:"lobby-chart-value-melee,attr"`
	LobbyChartValueDefense        int16 `bns:"lobby-chart-value-defense;max:100;default:0" json:"lobby-chart-value-defense" xml:"lobby-chart-value-defense,attr"`
	LobbyChartValueProtection     int16 `bns:"lobby-chart-value-protection;max:100;default:0" json:"lobby-chart-value-protection" xml:"lobby-chart-value-protection,attr"`
	LobbyChartValueDistance       int16 `bns:"lobby-chart-value-distance;max:100;default:0" json:"lobby-chart-value-distance" xml:"lobby-chart-value-distance,attr"`
}

// 指定表名
func (Jobspecialization) TableName() string {
	return "JobspecializationData.xml"
}

// 指定版本
func (Jobspecialization) TableVersion() string {
	return "0.4"
}

