package db

import (
	"time"
)

type EInvoiceInfo struct {
	UniqueDocRef    string    `db:"UniqueDocRef"`
	InvoiceID       string    `db:"InvoiceID"`
	CustCompanyName string    `db:"CustCompanyName"`
	PostingDate     time.Time `db:"PostingDate"`
	UniqueDocKey    string    `db:"UniqueDocKey"`
	WIPNumber       int       `db:"WIPNumber"`
	InvoiceTotal    float32   `db:"InvoiceTotal"`
	ReceiverEmail   string    `db:"ReceiverEmail"`
}

type PORecord struct {
	WIPLineOrPONo    float64 `db:"WIPLineOrPONo"`
	QuantityRequired float64 `db:"QuantityRequired"`
	PartNumber       string  `db:"PartNumber"`
	HeaderLogMagic   int32   `db:"HeaderLogMagic001"`
}

type WIPRecord struct {
	WIPNumber     float64 `db:"WIPNumber"`
	OrderQuantity float64 `db:"OrderQuantity"`
	PartNumber    string  `db:"PartNumber"`
}

type WIPAllRecord struct {
	LineType      string  `db:"LineType"`
	OrderQuantity int     `db:"ActualLineNoSort"`
	RTSCode       string  `db:"RTSCode"`
	Description   string  `db:"Description"`
	AllowedTime   float64 `db:"AllowedTime"`
	SellingPrice  float64 `db:"SellingPrice"`
}

// GoodsReceiptLine is one received part of a goods receipt (report F70).
type GoodsReceiptLine struct {
	PurchaseOrderNo float64 `db:"PurchaseOrderNo"`
	PartNumber      string  `db:"PartNumber"`
	Quantity        float64 `db:"QuantityReceived"`
	UnitPrice       float64 `db:"PurchasePriceEach"`
}
