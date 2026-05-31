package game

import (
	"bnszs-data/models"
)

// Goldenticket 模型
type Goldenticket struct {
	models.Record
	Id               int16 `bns:"id;key:true;required:true;min:1;max:30000" json:"id" xml:"id,attr"`
	Alias            string `bns:"alias;required:true;max:70" json:"alias" xml:"alias,attr"`
	Name             string `bns:"name;max:0" json:"name" xml:"name,attr"`
	TicketType       GoldenticketTicketType `bns:"ticket-type;required:true;max:0" json:"ticket-type" xml:"ticket-type,attr"`
	TicketItem       string `bns:"ticket-item;required:true;max:0" json:"ticket-item" xml:"ticket-item,attr"`
	TicketItemCount  int16 `bns:"ticket-item-count;min:-32768;max:32767;default:0" json:"ticket-item-count" xml:"ticket-item-count,attr"`
	TicketEnable     bool `bns:"ticket-enable;max:0;default:n" json:"ticket-enable" xml:"ticket-enable,attr"`
}

// 指定表名
func (Goldenticket) TableName() string {
	return "GoldenticketData.xml"
}

// 指定版本
func (Goldenticket) TableVersion() string {
	return "1.0"
}


// GoldenticketTicketType 枚举类型定义
type GoldenticketTicketType string

const (
	GoldenticketTicketType_NONE GoldenticketTicketType = "none"
	GoldenticketTicketType_SHUFFLE_GLYPH_COST_TICKET GoldenticketTicketType = "shuffle-glyph-cost-ticket"
	GoldenticketTicketType_SHUFFLE_WORLDACCOUNTCARD_COST_TICKET GoldenticketTicketType = "shuffle-worldaccountcard-cost-ticket"
	GoldenticketTicketType_TRANSFORM_COST_TICKET GoldenticketTicketType = "transform-cost-ticket"
	GoldenticketTicketType_IMPROVE_OPTION_DRAW_COST_TICKET GoldenticketTicketType = "improve-option-draw-cost-ticket"
	GoldenticketTicketType_EXTRACT_SKILL_COST_TICKET GoldenticketTicketType = "extract-skill-cost-ticket"
)

func (t *GoldenticketTicketType) UnmarshalText(text []byte) error {
	*t = GoldenticketTicketType(string(text))
	return nil
}

