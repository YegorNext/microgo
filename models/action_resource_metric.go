package models

import "time"

type ActionResourceMetric struct {
	ID             int       `gorm:"column:id;primaryKey" json:"id"`
	ActionID       int       `gorm:"column:action_id" json:"action_id"`
	CPUTime        int       `gorm:"column:cpu_time" json:"cpu_time"`
	RAMUsageMB     float64   `gorm:"column:ram_usage_mb" json:"ram_usage_mb"`
	ResponseTimeMs int       `gorm:"column:response_time_ms" json:"response_time_ms"`
	CollectedAt    time.Time `gorm:"column:collected_at" json:"collected_at"`
}

func (ActionResourceMetric) TableName() string {
	return "actionresourcemetric"
}
