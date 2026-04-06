package types

import (
	"encoding/json"
	"fmt"
	"time"

	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
	"github.com/google/uuid"
)

// Network represents an Ethereum network configuration
type Network struct {
	ID               uuid.UUID `json:"id" db:"network_id"`
	Name             string    `json:"name" db:"network_name"`
	ChainID          int64     `json:"chain_id" db:"chain_id"`
	RPCURL           string    `json:"rpc_url" db:"rpc_url"`
	WebSocketURL     *string   `json:"ws_url,omitempty" db:"ws_url"`
	BlockTimeSeconds int       `json:"block_time_seconds" db:"block_time_seconds"`
	IsActive         bool      `json:"is_active" db:"is_active"`
	CreatedAt        time.Time `json:"created_at" db:"created_at"`
	UpdatedAt        time.Time `json:"updated_at" db:"updated_at"`
}

// ContractMonitor represents a configured smart contract to monitor
type ContractMonitor struct {
	ID                 uuid.UUID      `json:"id" db:"monitor_id"`
	ContractAddress    common.Address `json:"contract_address" db:"contract_address"`
	Network            string         `json:"network" db:"network"`
	ContractName       *string        `json:"contract_name,omitempty" db:"contract_name"`
	ABIHash            string         `json:"abi_hash" db:"abi_hash"`
	ABIJSON            string         `json:"abi_json" db:"abi_json"`
	EventsToMonitor    []common.Hash  `json:"events_to_monitor" db:"events_to_monitor"`
	StartBlock         *int64         `json:"start_block,omitempty" db:"start_block"`
	LastProcessedBlock *int64         `json:"last_processed_block,omitempty" db:"last_processed_block"`
	IsActive           bool           `json:"is_active" db:"is_active"`
	CreatedAt          time.Time      `json:"created_at" db:"created_at"`
	UpdatedAt          time.Time      `json:"updated_at" db:"updated_at"`
}

// IndexedEvent represents a captured blockchain event
type IndexedEvent struct {
	ID              uuid.UUID              `json:"id" db:"event_id"`
	BlockNumber     int64                  `json:"block_number" db:"block_number"`
	BlockTimestamp  time.Time              `json:"block_timestamp" db:"block_timestamp"`
	TransactionHash common.Hash            `json:"transaction_hash" db:"transaction_hash"`
	LogIndex        uint                   `json:"log_index" db:"log_index"`
	ContractAddress common.Address         `json:"contract_address" db:"contract_address"`
	EventSignature  common.Hash            `json:"event_signature" db:"event_signature"`
	EventName       string                 `json:"event_name" db:"event_name"`
	EventParameters map[string]interface{} `json:"event_parameters" db:"event_parameters"`
	Network         string                 `json:"network" db:"network"`
	IndexedAt       time.Time              `json:"indexed_at" db:"indexed_at"`
	CreatedAt       time.Time              `json:"created_at" db:"created_at"`
}

// APIRequest represents an audit log of API requests (optional)
type APIRequest struct {
	ID               uuid.UUID              `json:"id" db:"request_id"`
	APIKey           *string                `json:"api_key,omitempty" db:"api_key"`
	Endpoint         string                 `json:"endpoint" db:"endpoint"`
	HTTPMethod       string                 `json:"http_method" db:"http_method"`
	StatusCode       int                    `json:"status_code" db:"status_code"`
	FiltersApplied   map[string]interface{} `json:"filters_applied" db:"filters_applied"`
	ResponseCount    int                    `json:"response_count" db:"response_count"`
	ProcessingTimeMS int                    `json:"processing_time_ms" db:"processing_time_ms"`
	UserAgent        *string                `json:"user_agent,omitempty" db:"user_agent"`
	ClientIP         *string                `json:"client_ip,omitempty" db:"client_ip"`
	RequestedAt      time.Time              `json:"requested_at" db:"requested_at"`
	CompletedAt      time.Time              `json:"completed_at" db:"completed_at"`
}

// EventFilter represents filters for querying indexed events
type EventFilter struct {
	Network         *string         `json:"network,omitempty"`
	ContractAddress *common.Address `json:"contract_address,omitempty"`
	EventSignature  *common.Hash    `json:"event_signature,omitempty"`
	FromBlock       *int64          `json:"from_block,omitempty"`
	ToBlock         *int64          `json:"to_block,omitempty"`
	FromTime        *time.Time      `json:"from_time,omitempty"`
	ToTime          *time.Time      `json:"to_time,omitempty"`
	Limit           int             `json:"limit" validate:"min=1,max=1000" default:"100"`
	Offset          int             `json:"offset" validate:"min=0" default:"0"`
}

// EventsResponse represents a paginated response of indexed events
type EventsResponse struct {
	Events []IndexedEvent `json:"events"`
	Total  int64          `json:"total"`
	Limit  int            `json:"limit"`
	Offset int            `json:"offset"`
}

// HealthStatus represents system health status
type HealthStatus struct {
	Status     string                     `json:"status"`
	Timestamp  time.Time                  `json:"timestamp"`
	Components map[string]ComponentHealth `json:"components,omitempty"`
	Uptime     string                     `json:"uptime,omitempty"`
	Version    string                     `json:"version,omitempty"`
}

// ComponentHealth represents health status of a system component
type ComponentHealth struct {
	Status    string                 `json:"status"`
	Details   map[string]interface{} `json:"details,omitempty"`
	Timestamp time.Time              `json:"timestamp"`
}

// SystemStats represents system statistics
type SystemStats struct {
	EventsTotal      int64                  `json:"events_total"`
	MonitorsTotal    int64                  `json:"monitors_total"`
	NetworksTotal    int64                  `json:"networks_total"`
	LastIndexedBlock *int64                 `json:"last_indexed_block,omitempty"`
	IndexingRate     float64                `json:"indexing_rate"` // events per second
	Uptime           string                 `json:"uptime"`
	DatabaseStats    map[string]interface{} `json:"database_stats,omitempty"`
	Timestamp        time.Time              `json:"timestamp"`
}

// CreateMonitorRequest represents a request to create a new contract monitor
type CreateMonitorRequest struct {
	ContractAddress common.Address `json:"contract_address" validate:"required"`
	Network         string         `json:"network" validate:"required"`
	ContractName    *string        `json:"contract_name,omitempty"`
	ABIJSON         string         `json:"abi_json" validate:"required"`
	EventsToMonitor []common.Hash  `json:"events_to_monitor,omitempty"`
	StartBlock      *int64         `json:"start_block,omitempty"`
}

// UpdateMonitorRequest represents a request to update an existing contract monitor
type UpdateMonitorRequest struct {
	ContractName    *string       `json:"contract_name,omitempty"`
	ABIJSON         *string       `json:"abi_json,omitempty"`
	EventsToMonitor []common.Hash `json:"events_to_monitor,omitempty"`
	IsActive        *bool         `json:"is_active,omitempty"`
}

// ErrorResponse represents an API error response
type ErrorResponse struct {
	Error   string                 `json:"error"`
	Code    string                 `json:"code,omitempty"`
	Message string                 `json:"message"`
	Details map[string]interface{} `json:"details,omitempty"`
}

// FromLog converts an Ethereum log to an IndexedEvent
func FromLog(log *types.Log, network string, eventName string, params map[string]interface{}) IndexedEvent {
	return IndexedEvent{
		ID:              uuid.New(),
		BlockNumber:     int64(log.BlockNumber),
		TransactionHash: log.TxHash,
		LogIndex:        uint(log.Index),
		ContractAddress: log.Address,
		EventSignature:  log.Topics[0], // First topic is usually the event signature
		EventName:       eventName,
		EventParameters: params,
		Network:         network,
		IndexedAt:       time.Now(),
		CreatedAt:       time.Now(),
	}
}

// Validate validates the EventFilter
func (f *EventFilter) Validate() error {
	if f.Limit < 1 || f.Limit > 1000 {
		return fmt.Errorf("limit must be between 1 and 1000")
	}
	if f.Offset < 0 {
		return fmt.Errorf("offset must be non-negative")
	}
	if f.FromBlock != nil && f.ToBlock != nil && *f.FromBlock > *f.ToBlock {
		return fmt.Errorf("from_block cannot be greater than to_block")
	}
	if f.FromTime != nil && f.ToTime != nil && f.FromTime.After(*f.ToTime) {
		return fmt.Errorf("from_time cannot be after to_time")
	}
	return nil
}

// Scan implements the sql.Scanner interface for common.Address
func (a *common.Address) Scan(value interface{}) error {
	switch v := value.(type) {
	case []byte:
		*a = common.BytesToAddress(v)
	case string:
		*a = common.HexToAddress(v)
	default:
		return fmt.Errorf("unsupported type for common.Address: %T", value)
	}
	return nil
}

// Scan implements the sql.Scanner interface for common.Hash
func (h *common.Hash) Scan(value interface{}) error {
	switch v := value.(type) {
	case []byte:
		*h = common.BytesToHash(v)
	case string:
		*h = common.HexToHash(v)
	default:
		return fmt.Errorf("unsupported type for common.Hash: %T", value)
	}
	return nil
}

// Scan implements the sql.Scanner interface for []common.Hash
func (h *[]common.Hash) Scan(value interface{}) error {
	switch v := value.(type) {
	case []byte:
		var hashes []string
		if err := json.Unmarshal(v, &hashes); err != nil {
			return err
		}
		*h = make([]common.Hash, len(hashes))
		for i, hashStr := range hashes {
			(*h)[i] = common.HexToHash(hashStr)
		}
	case string:
		var hashes []string
		if err := json.Unmarshal([]byte(v), &hashes); err != nil {
			return err
		}
		*h = make([]common.Hash, len(hashes))
		for i, hashStr := range hashes {
			(*h)[i] = common.HexToHash(hashStr)
		}
	default:
		return fmt.Errorf("unsupported type for []common.Hash: %T", value)
	}
	return nil
}

// Scan implements the sql.Scanner interface for map[string]interface{}
func (m *map[string]interface{}) Scan(value interface{}) error {
	switch v := value.(type) {
	case []byte:
		return json.Unmarshal(v, m)
	case string:
		return json.Unmarshal([]byte(v), m)
	default:
		return fmt.Errorf("unsupported type for map[string]interface{}: %T", value)
	}
}
