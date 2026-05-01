package models

import "time"

// MappingStatus indicates how completely a canonical SKU is linked to external systems.
type MappingStatus string

const (
	MappingStatusMapped   MappingStatus = "mapped"
	MappingStatusPartial  MappingStatus = "partial"
	MappingStatusUnmapped MappingStatus = "unmapped"
)

// IssueSeverity ranks reconciliation problems.
type IssueSeverity string

const (
	SeverityCritical IssueSeverity = "critical"
	SeverityHigh     IssueSeverity = "high"
	SeverityMedium   IssueSeverity = "medium"
	SeverityLow      IssueSeverity = "low"
)

// IssueType classifies a reconciliation finding.
type IssueType string

const (
	IssueOversellRisk        IssueType = "OVERSELL_RISK"
	IssueListedWhileOOS      IssueType = "LISTED_WHILE_OOS"
	IssueChannelDataMissing  IssueType = "CHANNEL_DATA_MISSING"
	IssueTotalListedMismatch IssueType = "TOTAL_LISTED_MISMATCH"
	IssueStaleSync           IssueType = "STALE_SYNC"
	IssueUnmappedSKU         IssueType = "UNMAPPED_SKU"
)

// Channel represents a sales channel.
type Channel string

const (
	ChannelShopify Channel = "shopify"
	ChannelMyntra  Channel = "myntra"
	ChannelAjio    Channel = "ajio"
)

var AllChannels = []Channel{ChannelShopify, ChannelMyntra, ChannelAjio}

// Product is the canonical catalog entry from Product_Master.
type Product struct {
	SKCode       string  `json:"sk_code"`
	Name         string  `json:"name"`
	Category     string  `json:"category"`
	Fabric       string  `json:"fabric"`
	Color        string  `json:"color"`
	Size         string  `json:"size"`
	MRP          float64 `json:"mrp"`
	SellingPrice float64 `json:"selling_price"`
	CostPrice    float64 `json:"cost_price"`
	Status       string  `json:"status"`
	Description  string  `json:"description"`
	HSN          string  `json:"hsn"`
	Weight       float64 `json:"weight"`
}

// SKUMapping links a canonical SK-code to external identifiers.
type SKUMapping struct {
	SKCode      string        `json:"sk_code"`
	WHCode      string        `json:"wh_code"`
	MyntraCode  string        `json:"myntra_code"`
	AjioCode    string        `json:"ajio_code"`
	Status      MappingStatus `json:"status"`
	LastUpdated time.Time     `json:"last_updated"`
}

// ChannelStock holds listed quantity and sync timestamp for one channel.
type ChannelStock struct {
	Channel  Channel   `json:"channel"`
	Quantity int       `json:"quantity"`
	LastSync time.Time `json:"last_sync"`
}

// InventorySnapshot is a point-in-time view of stock for a single canonical SKU.
type InventorySnapshot struct {
	SKCode        string         `json:"sk_code"`
	WarehouseQty  int            `json:"warehouse_qty"`
	ChannelStocks []ChannelStock `json:"channel_stocks"`
	TotalListed   int            `json:"total_listed"`
	Notes         string         `json:"notes"`
	SnapshotTime  time.Time      `json:"snapshot_time"`
}

// ReconciliationIssue is a single flagged problem discovered during reconciliation.
type ReconciliationIssue struct {
	ID          string        `json:"id"`
	SKCode      string        `json:"sk_code"`
	Type        IssueType     `json:"type"`
	Severity    IssueSeverity `json:"severity"`
	Channel     Channel       `json:"channel,omitempty"`
	Description string        `json:"description"`
	Expected    int           `json:"expected,omitempty"`
	Actual      int           `json:"actual,omitempty"`
	Delta       int           `json:"delta,omitempty"`
	DetectedAt  time.Time     `json:"detected_at"`
}

// ReturnRecord represents a single return event.
type ReturnRecord struct {
	OrderID      string    `json:"order_id"`
	SKCode       string    `json:"sk_code"`
	Platform     Channel   `json:"platform"`
	ReturnReason string    `json:"return_reason"`
	Condition    string    `json:"condition"`
	RefundAmount float64   `json:"refund_amount"`
	ReturnDate   time.Time `json:"return_date"`
}

// MappingCoverage summarises the state of the SKU mapping table.
type MappingCoverage struct {
	Total    int          `json:"total"`
	Mapped   int          `json:"mapped"`
	Partial  int          `json:"partial"`
	Unmapped int          `json:"unmapped"`
	Gaps     []MappingGap `json:"gaps"`
}

// MappingGap identifies a specific missing link.
type MappingGap struct {
	SKCode         string    `json:"sk_code"`
	MissingChannel []Channel `json:"missing_channels"`
}

// UnifiedInventoryView is the API-facing aggregate for a single SKU.
type UnifiedInventoryView struct {
	SKCode        string          `json:"sk_code"`
	ProductName   string          `json:"product_name"`
	Category      string          `json:"category"`
	Status        string          `json:"status"`
	MappingStatus MappingStatus   `json:"mapping_status"`
	WarehouseQty  int             `json:"warehouse_qty"`
	ChannelQty    map[Channel]int `json:"channel_qty"`
	TotalListed   int             `json:"total_listed"`
	OverSellRisk  int             `json:"oversell_risk"`
	Issues        []IssueType     `json:"issues,omitempty"`
}

// ValidationIssue is a data-quality problem found in the catalog or mapping data.
type ValidationIssue struct {
	SKCode      string `json:"sk_code"`
	Field       string `json:"field"`
	Rule        string `json:"rule"`
	Description string `json:"description"`
}

// ReconciliationReport is the aggregate output of a reconciliation run.
type ReconciliationReport struct {
	RunID            string                `json:"run_id"`
	RunAt            time.Time             `json:"run_at"`
	TotalSKUs        int                   `json:"total_skus"`
	Issues           []ReconciliationIssue `json:"issues"`
	ValidationIssues []ValidationIssue     `json:"validation_issues"`
	Summary          ReportSummary         `json:"summary"`
}

// ReportSummary provides high-level stats.
type ReportSummary struct {
	OversellCount      int `json:"oversell_count"`
	OOSListedCount     int `json:"oos_listed_count"`
	UnmappedCount      int `json:"unmapped_count"`
	StaleCount         int `json:"stale_count"`
	MismatchCount      int `json:"mismatch_count"`
	TotalOversellUnits int `json:"total_oversell_units"`
}
