package models

import (
	"strings"
	"time"
)

type MappingStatus string

const (
	MappingStatusMapped   MappingStatus = "mapped"
	MappingStatusPartial  MappingStatus = "partial"
	MappingStatusUnmapped MappingStatus = "unmapped"
)

type IssueSeverity string

const (
	SeverityCritical IssueSeverity = "critical"
	SeverityHigh     IssueSeverity = "high"
	SeverityMedium   IssueSeverity = "medium"
	SeverityLow      IssueSeverity = "low"
)

type IssueType string

const (
	IssueOversellRisk        IssueType = "OVERSELL_RISK"
	IssueListedWhileOOS      IssueType = "LISTED_WHILE_OOS"
	IssueChannelDataMissing  IssueType = "CHANNEL_DATA_MISSING"
	IssueTotalListedMismatch IssueType = "TOTAL_LISTED_MISMATCH"
	IssueStaleSync           IssueType = "STALE_SYNC"
	IssueUnmappedSKU         IssueType = "UNMAPPED_SKU"
)

type Channel string

const (
	ChannelShopify Channel = "shopify"
	ChannelMyntra  Channel = "myntra"
	ChannelAjio    Channel = "ajio"
)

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

type SKUMapping struct {
	SKCode      string        `json:"sk_code"`
	WHCode      string        `json:"wh_code"`
	MyntraCode  string        `json:"myntra_code"`
	AjioCode    string        `json:"ajio_code"`
	Status      MappingStatus `json:"status"`
	LastUpdated time.Time     `json:"last_updated"`
}

type ChannelStock struct {
	Channel  Channel   `json:"channel"`
	Quantity int       `json:"quantity"`
	LastSync time.Time `json:"last_sync"`
}

type InventorySnapshot struct {
	SKCode        string         `json:"sk_code"`
	WarehouseQty  int            `json:"warehouse_qty"`
	ChannelStocks []ChannelStock `json:"channel_stocks"`
	TotalListed   int            `json:"total_listed"`
	Notes         string         `json:"notes"`
	SnapshotTime  time.Time      `json:"snapshot_time"`
}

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

type MappingCoverage struct {
	Total    int          `json:"total"`
	Mapped   int          `json:"mapped"`
	Partial  int          `json:"partial"`
	Unmapped int          `json:"unmapped"`
	Gaps     []MappingGap `json:"gaps"`
}

type MappingGap struct {
	SKCode         string    `json:"sk_code"`
	MissingChannel []Channel `json:"missing_channels"`
}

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

type ValidationIssue struct {
	SKCode      string `json:"sk_code"`
	Field       string `json:"field"`
	Rule        string `json:"rule"`
	Description string `json:"description"`
}

type ReconciliationReport struct {
	RunID            string                `json:"run_id"`
	RunAt            time.Time             `json:"run_at"`
	TotalSKUs        int                   `json:"total_skus"`
	Issues           []ReconciliationIssue `json:"issues"`
	ValidationIssues []ValidationIssue     `json:"validation_issues"`
	Returns          *ReturnsInsights      `json:"returns,omitempty"`
	Summary          ReportSummary         `json:"summary"`
}

type ReportSummary struct {
	OversellCount      int `json:"oversell_count"`
	OOSListedCount     int `json:"oos_listed_count"`
	UnmappedCount      int `json:"unmapped_count"`
	StaleCount         int `json:"stale_count"`
	MismatchCount      int `json:"mismatch_count"`
	TotalOversellUnits int `json:"total_oversell_units"`
}

// ChannelReturn is one row from a channel returns CSV (e.g. returns_feb.csv).
type ChannelReturn struct {
	OrderID     string    `json:"order_id"`
	PlatformRaw string    `json:"platform"`
	Platform    Channel   `json:"platform_channel"` // inferred from PlatformRaw when recognised
	SKCode      string    `json:"sk_code"`          // may be blank in source data
	ProductName string    `json:"product_name"`
	ReturnDate  time.Time `json:"return_date"`
}

// ReturnsInsights summarizes return rows vs product & mapping masters (fixes “unanalysable returns”).
type ReturnsInsights struct {
	TotalRows int `json:"total_rows"`

	EmptySKCode    int `json:"empty_sk_code"`
	UnknownProduct int `json:"unknown_product_sku"`

	NoMappingRecord int `json:"no_mapping_row"`

	MappedSKUInMaster   int `json:"mapped_returns"`
	PartialSKUInMaster  int `json:"partial_mapping_returns"`
	UnmappedStatusSheet int `json:"mapping_row_status_unmapped"`

	ReturnsByPlatform map[string]int `json:"returns_by_platform"`
}

func NormalizeMappingStatusFromCSV(s string) (MappingStatus, bool) {
	switch strings.ToLower(strings.TrimSpace(s)) {
	case string(MappingStatusMapped):
		return MappingStatusMapped, true
	case string(MappingStatusPartial):
		return MappingStatusPartial, true
	case string(MappingStatusUnmapped):
		return MappingStatusUnmapped, true
	default:
		return "", false
	}
}
