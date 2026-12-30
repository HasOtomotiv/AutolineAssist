package compare

import (
	"math"
	"testing"

	"AutolineAssist/internal/db"
	"AutolineAssist/internal/invoice"
)

func line(qty, amount float64, codes ...string) invoice.Line {
	return invoice.Line{Codes: codes, Quantity: qty, Amount: amount}
}

func TestCompareStatuses(t *testing.T) {
	received := []db.GoodsReceiptLine{
		{PurchaseOrderNo: 2, PartNumber: "MA901 860 11 69/  9051", Quantity: 1, UnitPrice: 100.004},
		{PurchaseOrderNo: 1, PartNumber: "MN910143 01001164", Quantity: 3, UnitPrice: 10},
		{PurchaseOrderNo: 1, PartNumber: "MA906 460 17 00", Quantity: 2, UnitPrice: 50},
		{PurchaseOrderNo: 1, PartNumber: "DA000 053 58 58", Quantity: 2, UnitPrice: 5},
		{PurchaseOrderNo: 1, PartNumber: "MA111", Quantity: 1, UnitPrice: 7},
		// the same part on two orders
		{PurchaseOrderNo: 4, PartNumber: "MA222", Quantity: 1, UnitPrice: 10},
		{PurchaseOrderNo: 5, PartNumber: "MA222", Quantity: 3, UnitPrice: 20},
	}
	inv := &invoice.Invoice{PriceComparable: true, Lines: []invoice.Line{
		line(1, 100, "A9018601169 9051"),
		line(2, 20, "n910143001 no match", "N91014301001164"), // second code matches
		line(2, 102, "A 906 460 17 00"),
		line(1, 6, "MDA0000535858"), // supplier uses the prefixes too
		line(4, 70, "A222"),
		line(1, 25, "KARGO"),
		line(1, 1), line(1, 2), // no code: must not be merged
	}}
	res := Compare(received, inv)

	want := map[string]string{
		"MA901 860 11 69/  9051": StatusMatch,
		"MN910143 01001164":      StatusQuantity,
		"MA906 460 17 00":        StatusPrice,
		"DA000 053 58 58":        StatusBoth,
		"MA111":                  StatusOnlyAutoline,
		"MA222":                  StatusMatch,
	}
	for _, r := range res.Rows {
		if r.Autoline != nil && want[r.PartNumber] != r.Status {
			t.Errorf("%s: status %s, want %s", r.PartNumber, r.Status, want[r.PartNumber])
		}
		if r.PartNumber == "MA222" && (len(r.Orders) != 2 || r.Autoline.Lines != 2 || r.Autoline.UnitPrice != 17.5) {
			t.Errorf("MA222 not aggregated: %+v %+v", r, r.Autoline)
		}
	}
	if res.Counts[StatusOnlyInvoice] != 3 || len(res.Rows) != 9 {
		t.Errorf("counts %v, rows %d", res.Counts, len(res.Rows))
	}
	var diff float64
	for _, r := range res.Rows {
		diff += r.AmountDiff
	}
	if math.Abs(diff-(res.Invoice.Amount-res.Autoline.Amount)) > 1e-9 {
		t.Errorf("row differences %v do not add up to the total", diff)
	}
}

func TestPriceTolerance(t *testing.T) {
	for price, want := range map[float64]string{10.01: StatusMatch, 10.011: StatusPrice, 9.99: StatusMatch, 9.98: StatusPrice} {
		res := Compare([]db.GoodsReceiptLine{{PartNumber: "MA1", Quantity: 1, UnitPrice: 10}},
			&invoice.Invoice{PriceComparable: true, Lines: []invoice.Line{line(1, price, "A1")}})
		if got := res.Rows[0].Status; got != want {
			t.Errorf("price %v: %s, want %s", price, got, want)
		}
	}
}

func TestForeignCurrencyWithoutRateSkipsPrice(t *testing.T) {
	res := Compare([]db.GoodsReceiptLine{{PartNumber: "MA1", Quantity: 1, UnitPrice: 10}},
		&invoice.Invoice{Lines: []invoice.Line{line(1, 99, "A1")}})
	if res.Rows[0].Status != StatusMatch {
		t.Errorf("status %s", res.Rows[0].Status)
	}
}
