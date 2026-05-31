package models

import (
	"fmt"
	"strconv"
	"strings"
	"time"
)

// PropSeq 通用属性序列类型

type PropSeq string

func (t *PropSeq) UnmarshalText(text []byte) error {
	*t = PropSeq(string(text))
	return nil
}

// Vector16 表示16位向量
type Vector16 struct {
	X int16 `json:"x"`
	Y int16 `json:"y"`
	Z int16 `json:"z"`
}

// Vector32 表示32位向量
type Vector32 struct {
	X int32 `json:"x"`
	Y int32 `json:"y"`
	Z int32 `json:"z"`
}

// IColor 表示整数颜色
type IColor struct {
	R uint8 `json:"r"`
	G uint8 `json:"g"`
	B uint8 `json:"b"`
}

// FColor 表示浮点颜色
type FColor struct {
	R float32 `json:"r"`
	G float32 `json:"g"`
	B float32 `json:"b"`
}

// Box 表示盒子
type Box struct {
	Min Vector32 `json:"min"`
	Max Vector32 `json:"max"`
}

// Angle 表示角度
type Angle struct {
	Value float32 `json:"value"`
}

// 距离
type Distance struct {
	Value float32 `json:"value"`
}

func (d *Distance) UnmarshalText(text []byte) error {
	val, err := strconv.ParseFloat(string(text), 32)
	if err != nil {
		return fmt.Errorf("invalid distance format: %w", err)
	}
	d.Value = float32(val)
	return nil
}

// 速度
type Velocity struct {
	Value float32 `json:"value"`
}

func (d *Velocity) UnmarshalText(text []byte) error {
	val, err := strconv.ParseFloat(string(text), 32)
	if err != nil {
		return fmt.Errorf("invalid velocity format: %w", err)
	}
	d.Value = float32(val)
	return nil
}

// 脚本对象
type ScriptObj struct {
	Path string `json:"path"`
}

// 版本
type Version struct {
	Major int32 `json:"major"`
	Minor int32 `json:"minor"`
	Build int32 `json:"build"`
}

// 图标
type Icon struct {
	Texture string `json:"texture"`
	Index   int32  `json:"index"`
}

func (i *Icon) UnmarshalText(text []byte) error {
	parts := strings.Split(string(text), ",")
	if len(parts) != 2 {
		return fmt.Errorf("invalid icon format, expected 'Texture,Index'")
	}

	i.Texture = parts[0]
	idx, err := strconv.ParseInt(parts[1], 10, 32)
	if err != nil {
		return fmt.Errorf("invalid index format: %w", err)
	}
	i.Index = int32(idx)
	return nil
}

// 短时间
type Time32 struct {
	Value int32 `json:"value"`
}

// 长时间
type Time64 struct {
	Value int64 `json:"value"`
}

// 通用时间
type TimeUniversal struct {
	Value time.Time `json:"value"`
}