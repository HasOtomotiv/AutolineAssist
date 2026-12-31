package invoice

import (
	"archive/zip"
	"bytes"
	"context"
	"encoding/base64"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"golang.org/x/text/encoding/charmap"
)

const sample = `<?xml version="1.0" encoding="UTF-8"?>
<Invoice xmlns="urn:oasis:names:specification:ubl:schema:xsd:Invoice-2"
 xmlns:cac="urn:oasis:names:specification:ubl:schema:xsd:CommonAggregateComponents-2"
 xmlns:cbc="urn:oasis:names:specification:ubl:schema:xsd:CommonBasicComponents-2">
 <cbc:ID>MBT2026000000001</cbc:ID><cbc:UUID>0f8fad5b-d9cb-469f-a165-70867728950e</cbc:UUID>
 <cbc:IssueDate>2026-08-26</cbc:IssueDate><cbc:DocumentCurrencyCode>TRY</cbc:DocumentCurrencyCode>
 <cac:DespatchDocumentReference><cbc:ID>IRS2026000000485</cbc:ID></cac:DespatchDocumentReference>
 <cac:AccountingSupplierParty><cac:Party><cac:PartyName><cbc:Name>Örnek Tedarikçi A.Ş.</cbc:Name></cac:PartyName></cac:Party></cac:AccountingSupplierParty>
 <cac:InvoiceLine><cbc:ID>1</cbc:ID><cbc:InvoicedQuantity unitCode="C62">2.0000</cbc:InvoicedQuantity>
  <cbc:LineExtensionAmount currencyID="TRY">180.00</cbc:LineExtensionAmount>
  <cac:AllowanceCharge><cbc:Amount currencyID="TRY">20.00</cbc:Amount></cac:AllowanceCharge>
  <cac:Item><cbc:Name>KEMER KİLİDİ</cbc:Name>
   <cac:SellersItemIdentification><cbc:ID>A9018601169</cbc:ID></cac:SellersItemIdentification></cac:Item>
  <cac:Price><cbc:PriceAmount currencyID="TRY">100.00</cbc:PriceAmount></cac:Price></cac:InvoiceLine>
</Invoice>`

func zipped(t *testing.T, doc string) []byte {
	t.Helper()
	var b bytes.Buffer
	w := zip.NewWriter(&b)
	f, _ := w.Create("invoice.xml")
	io.WriteString(f, doc)
	if err := w.Close(); err != nil {
		t.Fatal(err)
	}
	return b.Bytes()
}

func TestParse(t *testing.T) {
	z := zipped(t, sample)
	latin, err := charmap.Windows1254.NewEncoder().String(strings.Replace(sample, "UTF-8", "windows-1254", 1))
	if err != nil {
		t.Fatal(err)
	}
	for name, data := range map[string][]byte{
		"xml": []byte(sample), "bom": []byte("\xef\xbb\xbf" + sample), "zip": z,
		"base64 zip": []byte(base64.StdEncoding.EncodeToString(z)), "windows-1254": []byte(latin),
	} {
		inv, err := Parse(data)
		if err != nil {
			t.Errorf("%s: %v", name, err)
			continue
		}
		l := inv.Lines[0]
		if inv.ID != "MBT2026000000001" || inv.Supplier != "Örnek Tedarikçi A.Ş." || inv.Despatches[0] != "IRS2026000000485" ||
			l.Codes[0] != "A9018601169" || l.Quantity != 2 || l.Amount != 180 || !inv.PriceComparable {
			t.Errorf("%s: %+v", name, inv)
		}
	}
	for _, bad := range []string{"", "garbage", "<html/>", "PK\x03\x04broken"} {
		if _, err := Parse([]byte(bad)); err == nil {
			t.Errorf("%q: expected an error", bad)
		}
	}
}

func TestForeignCurrency(t *testing.T) {
	eur := strings.ReplaceAll(strings.ReplaceAll(sample, `"TRY"`, `"EUR"`), ">TRY<", ">EUR<")
	inv, err := Parse([]byte(eur))
	if err != nil || inv.PriceComparable || inv.Lines[0].Amount != 180 {
		t.Errorf("without rate: %+v %v", inv, err)
	}
	inv, err = Parse([]byte(strings.Replace(eur, "<cac:InvoiceLine>",
		"<cac:PricingExchangeRate><cbc:CalculationRate>50.5</cbc:CalculationRate></cac:PricingExchangeRate><cac:InvoiceLine>", 1)))
	if err != nil || !inv.PriceComparable || inv.Lines[0].Amount != 9090 {
		t.Errorf("with rate: %+v %v", inv, err)
	}
}

func soapReply(w http.ResponseWriter, body string) {
	w.Header().Set("Content-Type", "text/xml")
	fmt.Fprintf(w, `<s:Envelope xmlns:s="http://schemas.xmlsoap.org/soap/envelope/"><s:Body>%s</s:Body></s:Envelope>`, body)
}

func TestFetchELogo(t *testing.T) {
	const missing = "00000000-0000-0000-0000-000000000000"
	data := base64.StdEncoding.EncodeToString(zipped(t, sample))
	loggedOut := 0
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		req, _ := io.ReadAll(r.Body)
		switch action := r.Header.Get("SOAPAction"); {
		case strings.HasSuffix(action, "/Login"):
			soapReply(w, `<LoginResponse xmlns="http://tempuri.org/"><LoginResult>true</LoginResult><sessionID>s1</sessionID></LoginResponse>`)
		case strings.HasSuffix(action, "/Logout"):
			loggedOut++
			soapReply(w, `<LogoutResponse xmlns="http://tempuri.org/"/>`)
		case bytes.Contains(req, []byte(missing)):
			soapReply(w, `<GetDocumentDataResponse xmlns="http://tempuri.org/"><GetDocumentDataResult><resultCode>0</resultCode></GetDocumentDataResult></GetDocumentDataResponse>`)
		default:
			soapReply(w, `<GetDocumentDataResponse xmlns="http://tempuri.org/"><GetDocumentDataResult><resultCode>1</resultCode></GetDocumentDataResult><document><binaryData><Value>`+data+`</Value></binaryData></document></GetDocumentDataResponse>`)
		}
	}))
	defer srv.Close()
	c := Config{Provider: "elogo", User: "u", Password: "p", URL: srv.URL}
	inv, err := c.Fetch(context.Background(), "0f8fad5b-d9cb-469f-a165-70867728950e")
	if err != nil || inv.ID != "MBT2026000000001" {
		t.Fatalf("%+v %v", inv, err)
	}
	if _, err := c.Fetch(context.Background(), missing); !errors.Is(err, ErrNotFound) {
		t.Errorf("missing invoice: %v", err)
	}
	if loggedOut != 2 {
		t.Errorf("logged out %d times, want 2", loggedOut)
	}
}

func TestFetchEFinans(t *testing.T) {
	data := base64.StdEncoding.EncodeToString(zipped(t, sample))
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/user" {
			w.Header().Add("Set-Cookie", "PROD_CSAPSESSIONID=abc; Path=/")
			soapReply(w, `<x/>`)
			return
		}
		if r.Header.Get("Cookie") != "PROD_CSAPSESSIONID=abc" {
			t.Errorf("cookie %q", r.Header.Get("Cookie"))
		}
		soapReply(w, `<ns2:gelenBelgeIndirExtResponse xmlns:ns2="http://service.connector.uut.cs.com.tr/"><return>`+data+`</return></ns2:gelenBelgeIndirExtResponse>`)
	}))
	defer srv.Close()
	c := Config{Provider: "efinans", User: "u", Password: "p", VKN: "1234567890", URL: srv.URL, UserURL: srv.URL + "/user"}
	inv, err := c.Fetch(context.Background(), "0f8fad5b-d9cb-469f-a165-70867728950e")
	if err != nil || inv.ID != "MBT2026000000001" {
		t.Fatalf("%+v %v", inv, err)
	}
}

func TestLoadConfig(t *testing.T) {
	file := filepath.Join(t.TempDir(), "config.toml")
	if _, err := LoadConfig(file); !errors.Is(err, ErrNotConfigured) {
		t.Errorf("missing file: %v", err)
	}
	os.WriteFile(file, []byte("AutolineDS=\"x\"\nport=8080\n"), 0o600)
	if _, err := LoadConfig(file); !errors.Is(err, ErrNotConfigured) {
		t.Errorf("no [edoc] section: %v", err)
	}
	os.WriteFile(file, []byte("AutolineDS=\"x\"\nport=8080\n\n[edoc]\nprovider = \"efinans\"\nuser = \"u\"\npassword = \"p\"\n"), 0o600)
	if _, err := LoadConfig(file); !errors.Is(err, ErrNotConfigured) {
		t.Errorf("efinans without vkn: %v", err)
	}
	os.WriteFile(file, []byte("AutolineDS=\"x\"\nport=8080\n\n[edoc]\nprovider = \"elogo\"\nuser = \"u\"\npassword = \"p\"\n"), 0o600)
	if c, err := LoadConfig(file); err != nil || c.User != "u" {
		t.Errorf("%+v %v", c, err)
	}
}

func TestReadableFault(t *testing.T) {
	raw := errors.New(`elogo login: HTTP Status 500: <s:Envelope><s:Body><s:Fault><faultcode>s:IdmLoginFailed</faultcode>` +
		`<faultstring xml:lang="tr-TR">Kullanıcı adı veya şifre hatalı &amp; kapalı.</faultstring></s:Fault></s:Body></s:Envelope>`)
	want := "elogo login: HTTP Status 500: Kullanıcı adı veya şifre hatalı & kapalı. (IdmLoginFailed)"
	if got := readableFault(raw).Error(); got != want {
		t.Errorf("got %q", got)
	}
	plain := errors.New("dial tcp: timeout")
	if readableFault(plain) != plain {
		t.Error("a plain error must stay unchanged")
	}
}
