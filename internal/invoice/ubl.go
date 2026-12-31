// Package invoice downloads supplier e-invoices through edoc-bridge and reads
// the parts of UBL-TR that are needed to compare them with Autoline.
package invoice

import (
	"archive/zip"
	"bytes"
	"encoding/base64"
	"encoding/xml"
	"errors"
	"fmt"
	"io"
	"math"
	"path"
	"strings"

	"golang.org/x/text/encoding/htmlindex"
)

const maxXMLSize = 64 << 20

// Invoice is the comparable content of a UBL-TR invoice. Prices are in TRY
// unless PriceComparable is false.
type Invoice struct {
	ID           string   `json:"id"`
	UUID         string   `json:"uuid"`
	Date         string   `json:"date"`
	Supplier     string   `json:"supplier"`
	Currency     string   `json:"currency"`
	ExchangeRate float64  `json:"exchangeRate"`
	Despatches   []string `json:"despatches"`
	// PriceComparable is false for a foreign currency invoice without an
	// exchange rate.
	PriceComparable bool   `json:"priceComparable"`
	Lines           []Line `json:"-"`
}

// Line is one invoice line. Codes lists every value that may be the part
// number, most reliable first.
type Line struct {
	Codes            []string `json:"-"`
	SellerCode       string   `json:"sellerCode"`
	ManufacturerCode string   `json:"manufacturerCode"`
	BuyerCode        string   `json:"buyerCode"`
	Name             string   `json:"name"`
	Quantity         float64  `json:"quantity"`
	// Amount is the line total after line discounts, without VAT.
	Amount float64 `json:"amount"`
}

// UnitPrice is the net price of one unit.
func (l Line) UnitPrice() float64 {
	if l.Quantity == 0 {
		return 0
	}
	return l.Amount / l.Quantity
}

type money struct {
	Value    float64 `xml:",chardata"`
	Currency string  `xml:"currencyID,attr"`
}

type ublParty struct {
	Name   string `xml:"PartyName>Name"`
	First  string `xml:"Person>FirstName"`
	Family string `xml:"Person>FamilyName"`
}

type ublInvoice struct {
	XMLName    xml.Name
	ID         string   `xml:"ID"`
	UUID       string   `xml:"UUID"`
	IssueDate  string   `xml:"IssueDate"`
	Currency   string   `xml:"DocumentCurrencyCode"`
	Rate       float64  `xml:"PricingExchangeRate>CalculationRate"`
	Despatches []string `xml:"DespatchDocumentReference>ID"`
	Supplier   ublParty `xml:"AccountingSupplierParty>Party"`
	Lines      []struct {
		Quantity float64 `xml:"InvoicedQuantity"`
		Amount   money   `xml:"LineExtensionAmount"`
		Item     struct {
			Name         string `xml:"Name"`
			Description  string `xml:"Description"`
			Seller       string `xml:"SellersItemIdentification>ID"`
			Manufacturer string `xml:"ManufacturersItemIdentification>ID"`
			Buyer        string `xml:"BuyersItemIdentification>ID"`
			Standard     string `xml:"StandardItemIdentification>ID"`
		} `xml:"Item"`
	} `xml:"InvoiceLine"`
}

// Parse reads an invoice from the raw UBL XML or from the ZIP the integrators
// deliver.
func Parse(data []byte) (*Invoice, error) {
	doc, err := extractXML(data)
	if err != nil {
		return nil, err
	}
	dec := xml.NewDecoder(bytes.NewReader(doc))
	dec.CharsetReader = func(charset string, r io.Reader) (io.Reader, error) {
		enc, err := htmlindex.Get(charset)
		if err != nil {
			return nil, err
		}
		return enc.NewDecoder().Reader(r), nil
	}
	var u ublInvoice
	if err := dec.Decode(&u); err != nil {
		return nil, fmt.Errorf("parse invoice XML: %w", err)
	}
	if u.XMLName.Local != "Invoice" {
		return nil, fmt.Errorf("document is a UBL %q, not an Invoice", u.XMLName.Local)
	}

	inv := &Invoice{
		ID:              strings.TrimSpace(u.ID),
		UUID:            strings.TrimSpace(u.UUID),
		Date:            strings.TrimSpace(u.IssueDate),
		Supplier:        strings.TrimSpace(u.Supplier.Name),
		Currency:        strings.ToUpper(strings.TrimSpace(u.Currency)),
		ExchangeRate:    1,
		PriceComparable: true,
		Despatches:      []string{},
	}
	if inv.Supplier == "" {
		inv.Supplier = strings.TrimSpace(u.Supplier.First + " " + u.Supplier.Family)
	}
	if inv.Currency == "" {
		inv.Currency = "TRY"
	}
	if inv.Currency != "TRY" {
		inv.ExchangeRate = u.Rate
		inv.PriceComparable = u.Rate > 0
	}
	for _, d := range u.Despatches {
		if d = strings.TrimSpace(d); d != "" {
			inv.Despatches = append(inv.Despatches, d)
		}
	}
	for _, l := range u.Lines {
		line := Line{
			SellerCode:       strings.TrimSpace(l.Item.Seller),
			ManufacturerCode: strings.TrimSpace(l.Item.Manufacturer),
			BuyerCode:        strings.TrimSpace(l.Item.Buyer),
			Name:             strings.TrimSpace(l.Item.Name),
			Quantity:         l.Quantity,
			Amount:           l.Amount.Value,
		}
		if inv.PriceComparable && !strings.EqualFold(l.Amount.Currency, "TRY") {
			line.Amount *= inv.ExchangeRate
		}
		if math.IsNaN(line.Quantity) || math.IsInf(line.Quantity, 0) || math.IsNaN(line.Amount) || math.IsInf(line.Amount, 0) {
			return nil, errors.New("invoice line has an invalid number")
		}
		for _, c := range []string{l.Item.Seller, l.Item.Manufacturer, l.Item.Buyer, l.Item.Standard, l.Item.Name, l.Item.Description} {
			if c = strings.TrimSpace(c); c != "" {
				line.Codes = append(line.Codes, c)
			}
		}
		inv.Lines = append(inv.Lines, line)
	}
	return inv, nil
}

// extractXML accepts XML, ZIP, and either of them encoded once more in base64.
func extractXML(data []byte) ([]byte, error) {
	if !isXML(data) && !isZip(data) {
		again, err := base64.StdEncoding.DecodeString(strings.Join(strings.Fields(string(data)), ""))
		if err != nil || (!isXML(again) && !isZip(again)) {
			return nil, errors.New("downloaded document is neither XML nor ZIP")
		}
		data = again
	}
	if isXML(data) {
		return data, nil
	}
	zr, err := zip.NewReader(bytes.NewReader(data), int64(len(data)))
	if err != nil {
		return nil, fmt.Errorf("open invoice ZIP: %w", err)
	}
	for _, f := range zr.File {
		if !strings.EqualFold(path.Ext(f.Name), ".xml") {
			continue
		}
		rc, err := f.Open()
		if err != nil {
			return nil, fmt.Errorf("open %s in ZIP: %w", f.Name, err)
		}
		defer rc.Close()
		doc, err := io.ReadAll(io.LimitReader(rc, maxXMLSize+1))
		if err != nil {
			return nil, fmt.Errorf("read %s in ZIP: %w", f.Name, err)
		}
		if len(doc) > maxXMLSize {
			return nil, errors.New("invoice XML is too large")
		}
		return doc, nil
	}
	return nil, errors.New("no XML file in the invoice ZIP")
}

func isZip(b []byte) bool { return bytes.HasPrefix(b, []byte("PK\x03\x04")) }

func isXML(b []byte) bool {
	return bytes.HasPrefix(bytes.TrimLeft(b, "\xef\xbb\xbf \t\r\n"), []byte("<"))
}
