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
// decimals. The UI applies the tolerance of the user to the same rows.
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
	s.merge(Side{Quantity: quantity, Amount: amount, Lines: 1})
}

func (s *Side) merge(o Side) {
	s.Quantity += o.Quantity
	s.Amount += o.Amount
	s.Lines += o.Lines
	if s.Quantity != 0 {
		s.UnitPrice = s.Amount / s.Quantity
	}
}

// Row is one part. A side is nil when the part is missing there. Differences
// are invoice minus Autoline.
type Row struct {
	Key          string  `json:"key"`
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

// Key simplifies a part number so that both sides can be grouped: only letters
// and digits, upper case, without the Autoline franchise prefix. The prefix is
// removed the same way as in the order export: a leading M, then a leading D.
func Key(partNumber string) string {
	full := normalize(partNumber)
	key := strings.TrimPrefix(strings.TrimPrefix(full, "M"), "D")
	if key == "" {
		return full
	}
	return key
}

// InvoiceKey is the key of an invoice line: that of its most reliable code.
func InvoiceKey(l invoice.Line) string {
	if len(l.Codes) == 0 {
		return ""
	}
	return Key(l.Codes[0])
}

// invoiceGroup is the sum of the invoice lines with the same key.
type invoiceGroup struct {
	Side
	key   string
	name  string
	codes []string
}

func groupReceived(received []db.GoodsReceiptLine) []*Row {
	var rows []*Row
	byKey := map[string]*Row{}
	for _, l := range received {
		key := Key(l.PartNumber)
		row := byKey[key]
		if row == nil {
			row = &Row{Key: key, PartNumber: strings.TrimSpace(l.PartNumber), Autoline: &Side{}, Orders: []int64{}}
			byKey[key] = row
			rows = append(rows, row)
		}
		row.Autoline.add(l.Quantity, l.UnitPrice*l.Quantity)
		if order := int64(l.PurchaseOrderNo); !slices.Contains(row.Orders, order) {
			row.Orders = append(row.Orders, order)
		}
	}
	return rows
}

func groupInvoice(lines []invoice.Line) []*invoiceGroup {
	var groups []*invoiceGroup
	byKey := map[string]*invoiceGroup{}
	for _, l := range lines {
		key := InvoiceKey(l)
		g := byKey[key]
		// Lines without any code stay separate.
		if g == nil || key == "" {
			g = &invoiceGroup{key: key, name: l.Name}
			byKey[key] = g
			groups = append(groups, g)
		}
		g.add(l.Quantity, l.Amount)
		for _, c := range l.Codes {
			if !slices.Contains(g.codes, c) {
				g.codes = append(g.codes, c)
			}
		}
	}
	return groups
}

// Compare first groups each list by Key and adds up quantities and amounts, then
// compares the groups. The unit price of a group is its weighted average.
func Compare(received []db.GoodsReceiptLine, inv *invoice.Invoice) Result {
	res := Result{Rows: []*Row{}, Counts: map[string]int{}}
	byKey := map[string]*Row{}
	for _, row := range groupReceived(received) {
		byKey[row.Key] = row
		res.Rows = append(res.Rows, row)
		res.Autoline.merge(*row.Autoline)
	}
	for _, g := range groupInvoice(inv.Lines) {
		row, code := findRow(byKey, g.codes)
		if row == nil {
			row = &Row{Key: g.key, Orders: []int64{}}
			res.Rows = append(res.Rows, row)
		}
		if row.Invoice == nil {
			row.Invoice = &Side{}
			row.InvoiceCode = code
			row.Name = g.name
		}
		row.Invoice.merge(g.Side)
		res.Invoice.merge(g.Side)
	}

	for _, row := range res.Rows {
		row.evaluate(inv.PriceComparable)
		res.Counts[row.Status]++
	}
	return res
}

// findRow looks for the Autoline group of any of the codes. Without a match it
// returns the first code for display.
func findRow(byKey map[string]*Row, codes []string) (*Row, string) {
	for _, c := range codes {
		for _, key := range []string{normalize(c), Key(c)} {
			if row := byKey[key]; row != nil && key != "" {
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
