// Package compare matches the parts of an Autoline goods receipt with the lines
// of a supplier invoice by part number, quantity and unit price.
package compare

import (
	"math"
	"slices"
	"strings"
	"unicode"

	"AutolineAssist/internal/db"
	"AutolineAssist/internal/invoice"
)

// PriceTolerance is the largest unit price difference (TRY) that still counts
// as equal. The invoice unit price is derived from a line total rounded to two
// decimals.
const PriceTolerance = 0.01

const quantityTolerance = 0.0001

// Status values of a Row.
const (
	StatusMatch        = "match"
	StatusQuantity     = "quantity"
	StatusPrice        = "price"
	StatusBoth         = "quantity_price"
	StatusOnlyAutoline = "only_autoline"
	StatusOnlyInvoice  = "only_invoice"
)

// Side is the total of one part on one side.
type Side struct {
	Quantity  float64 `json:"quantity"`
	UnitPrice float64 `json:"unitPrice"`
	Amount    float64 `json:"amount"`
	Lines     int     `json:"lines"`
}

func (s *Side) add(quantity, amount float64) {
	s.Quantity += quantity
	s.Amount += amount
	s.Lines++
	if s.Quantity != 0 {
		s.UnitPrice = s.Amount / s.Quantity
	}
}

// Row is one part. A side is nil when the part is missing there. Differences
// are invoice minus Autoline.
type Row struct {
	PartNumber   string  `json:"partNumber"`
	InvoiceCode  string  `json:"invoiceCode"`
	Name         string  `json:"name"`
	Orders       []int64 `json:"orders"`
	Autoline     *Side   `json:"autoline"`
	Invoice      *Side   `json:"invoice"`
	QuantityDiff float64 `json:"quantityDiff"`
	PriceDiff    float64 `json:"priceDiff"`
	AmountDiff   float64 `json:"amountDiff"`
	Status       string  `json:"status"`
}

// Result is the whole comparison.
type Result struct {
	Rows     []*Row         `json:"rows"`
	Counts   map[string]int `json:"counts"`
	Autoline Side           `json:"autoline"`
	Invoice  Side           `json:"invoice"`
}

// normalize keeps only letters and digits, in upper case.
func normalize(code string) string {
	return strings.Map(func(r rune) rune {
		if unicode.IsLetter(r) || unicode.IsDigit(r) {
			return unicode.ToUpper(r)
		}
		return -1
	}, code)
}

// autolineKey removes the Autoline franchise prefix the same way as the order
// export: a leading M, then a leading D.
func autolineKey(partNumber string) string {
	full := normalize(partNumber)
	key := strings.TrimPrefix(strings.TrimPrefix(full, "M"), "D")
	if key == "" {
		return full
	}
	return key
}

// Compare groups both lists by part number and compares them. Several lines of
// the same part are added up; their unit price is the weighted average.
func Compare(received []db.GoodsReceiptLine, inv *invoice.Invoice) Result {
	res := Result{Rows: []*Row{}, Counts: map[string]int{}}
	byKey := map[string]*Row{}

	for _, l := range received {
		key := autolineKey(l.PartNumber)
		row := byKey[key]
		if row == nil {
			row = &Row{PartNumber: strings.TrimSpace(l.PartNumber), Autoline: &Side{}, Orders: []int64{}}
			byKey[key] = row
			res.Rows = append(res.Rows, row)
		}
		amount := l.UnitPrice * l.Quantity
		row.Autoline.add(l.Quantity, amount)
		res.Autoline.add(l.Quantity, amount)
		if order := int64(l.PurchaseOrderNo); !slices.Contains(row.Orders, order) {
			row.Orders = append(row.Orders, order)
		}
	}

	for _, l := range inv.Lines {
		row, code := findRow(byKey, l.Codes)
		if row == nil {
			key := normalize(code)
			row = &Row{Orders: []int64{}}
			// Lines without any code stay separate.
			if key != "" {
				byKey[key] = row
			}
			res.Rows = append(res.Rows, row)
		}
		if row.Invoice == nil {
			row.Invoice = &Side{}
			row.InvoiceCode = code
			row.Name = l.Name
		}
		row.Invoice.add(l.Quantity, l.Amount)
		res.Invoice.add(l.Quantity, l.Amount)
	}

	for _, row := range res.Rows {
		row.evaluate(inv.PriceComparable)
		res.Counts[row.Status]++
	}
	return res
}

// findRow looks up every candidate code. Without a match it returns the first
// code for display.
func findRow(byKey map[string]*Row, codes []string) (*Row, string) {
	for _, c := range codes {
		if key := normalize(c); key != "" {
			if row := byKey[key]; row != nil {
				return row, c
			}
			if row := byKey[autolineKey(c)]; row != nil {
				return row, c
			}
		}
	}
	if len(codes) == 0 {
		return nil, ""
	}
	return nil, codes[0]
}

func (r *Row) evaluate(withPrice bool) {
	switch {
	case r.Invoice == nil:
		r.Status = StatusOnlyAutoline
		r.QuantityDiff = -r.Autoline.Quantity
		r.AmountDiff = -r.Autoline.Amount
		return
	case r.Autoline == nil:
		r.Status = StatusOnlyInvoice
		r.QuantityDiff = r.Invoice.Quantity
		r.AmountDiff = r.Invoice.Amount
		return
	}
	r.QuantityDiff = r.Invoice.Quantity - r.Autoline.Quantity
	r.PriceDiff = r.Invoice.UnitPrice - r.Autoline.UnitPrice
	r.AmountDiff = r.Invoice.Amount - r.Autoline.Amount

	quantity := math.Abs(r.QuantityDiff) > quantityTolerance
	price := withPrice && math.Abs(r.PriceDiff) > PriceTolerance+1e-9
	switch {
	case quantity && price:
		r.Status = StatusBoth
	case quantity:
		r.Status = StatusQuantity
	case price:
		r.Status = StatusPrice
	default:
		r.Status = StatusMatch
	}
}
