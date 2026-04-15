package models

type Json struct {
	Complete bool        `json:"complete"`
	Data     interface{} `json:"data,omitempty"`
}
