package dto

import (
	"encoding/json"
	"time"
)

// ============ 推送 ============

type SyncChange struct {
	EntityType     string          `json:"entity_type" binding:"required,oneof=transaction todo"`
	Op             string          `json:"op" binding:"required,oneof=create update delete"`
	ClientUUID     string          `json:"client_uuid" binding:"required"`
	BaseVersion    *time.Time      `json:"base_version,omitempty"` // update/delete 必传
	LocalUpdatedAt time.Time       `json:"local_updated_at"`
	Data           json.RawMessage `json:"data,omitempty"` // create/update 必传
}

type SyncPushReq struct {
	DeviceID string       `json:"device_id"`
	Changes  []SyncChange `json:"changes" binding:"required,dive"`
}

type SyncResult struct {
	ClientUUID      string          `json:"client_uuid"`
	Status          string          `json:"status"` // ok | conflict | error
	ServerID        *uint           `json:"server_id,omitempty"`
	ServerUpdatedAt *time.Time      `json:"server_updated_at,omitempty"`
	ConflictType    string          `json:"conflict_type,omitempty"`
	ServerData      json.RawMessage `json:"server_data,omitempty"`
	ClientData      json.RawMessage `json:"client_data,omitempty"`
	ErrorMsg        string          `json:"error_msg,omitempty"`
}

type SyncPushResp struct {
	ServerTime time.Time    `json:"server_time"`
	Results    []SyncResult `json:"results"`
}

// ============ 拉取 ============

type EntityChanges struct {
	Created []interface{} `json:"created"`
	Updated []interface{} `json:"updated"`
	Deleted []string      `json:"deleted"` // 只返回 client_uuid
}

type SyncPullResp struct {
	ServerTime time.Time                `json:"server_time"`
	NextSince  time.Time                `json:"next_since"`
	HasMore    bool                     `json:"has_more"`
	Changes    map[string]EntityChanges `json:"changes"`
}
