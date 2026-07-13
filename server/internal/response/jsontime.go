package response

import (
	"database/sql/driver"
	"fmt"
	"time"
)

// timeLayout 前端 dayjs 可解析的时间格式，对齐 Java 序列化输出。
const timeLayout = "2006-01-02 15:04:05"

// JSONTime 包装 time.Time，序列化为 "2006-01-02 15:04:05" 字符串。
type JSONTime time.Time

// MarshalJSON 输出为固定格式字符串；零值输出 null。
func (t JSONTime) MarshalJSON() ([]byte, error) {
	tt := time.Time(t)
	if tt.IsZero() {
		return []byte("null"), nil
	}
	return []byte(fmt.Sprintf("%q", tt.Format(timeLayout))), nil
}

// UnmarshalJSON 解析固定格式字符串。
func (t *JSONTime) UnmarshalJSON(data []byte) error {
	s := string(data)
	if s == "null" || s == `""` {
		return nil
	}
	parsed, err := time.ParseInLocation(`"`+timeLayout+`"`, s, time.Local)
	if err != nil {
		return err
	}
	*t = JSONTime(parsed)
	return nil
}

// Value 实现 driver.Valuer，便于直接用于数据库。
func (t JSONTime) Value() (driver.Value, error) {
	return time.Time(t), nil
}

// FromTime 由 time.Time 构造 JSONTime。
func FromTime(tt time.Time) JSONTime {
	return JSONTime(tt)
}

// FromTimePtr 由 *time.Time 构造 *JSONTime（nil 安全）。
func FromTimePtr(tt *time.Time) *JSONTime {
	if tt == nil {
		return nil
	}
	jt := JSONTime(*tt)
	return &jt
}
