package db

import (
	"bytes"
	"context"
	"fmt"

	"github.com/jmoiron/sqlx"
	"golang.org/x/text/encoding/charmap"

	"strings"

	log "github.com/sirupsen/logrus"
)

type DB = sqlx.DB

var Db *DB

func DecodeWindows1254(str string) string {
	sr := strings.NewReader(str)
	tr := charmap.Windows1254.NewDecoder().Reader(sr)
	buf := new(bytes.Buffer)
	buf.ReadFrom(tr)
	return buf.String()
}

func GetInvoiceInfo(DocNumber string) (EInvoiceInfo, error) {

	ii := EInvoiceInfo{}

	err := Db.QueryRowx(`select top 1 UniqueDocRef, InvoiceID, CustCompanyName, PostingDate, UniqueDocKey, WIPNumber, InvoiceTotal, ReceiverEmail 
								from CS_TR_EINVOICEHEADER 
								where InvoiceID<>'' and UniqueDocKey=? and PostingDate>='2019/01/01'`, DocNumber).StructScan(&ii)

	if err != nil {

		log.Errorf("Read failed (%v).\n", err)
		return ii, err
	}

	ii.CustCompanyName = DecodeWindows1254(ii.CustCompanyName)

	return ii, err
}

func GetPORecords(Loc string, PONumber string) ([]*PORecord, error) {
	// select WIPLineOrPONo ,QuantityAdvised,QuantityReceived,QuantityRequired,CustomerOrderNo,CustomerCode ,PartNumber,AccountNumber,BINLocation
	var PORecords []*PORecord

	sqlQuery := fmt.Sprintf(`select WIPLineOrPONo, QuantityRequired, PartNumber, HeaderLogMagic001 from PC_%s_PurchaseTransactions where PurchaseOrderNo= ? order by PartNumberPacked`, Loc)
	log.Debugf("PO Nomber: %s, orgu : %s", PONumber, sqlQuery)

	err := Db.Select(&PORecords, sqlQuery, PONumber)

	return PORecords, err
}

func GetChassisNumber(Loc string, RecordNumber int32) (string, error) {
	// select ChassisNumber from SO_10_HeaderLog where RecordNumber=4791348
	sqlQuery := fmt.Sprintf(`select ChassisNumber from SO_%s_HeaderLog where RecordNumber= ?`, Loc)
	log.Debugf("RecordNumber: %d, orgu : %s", RecordNumber, sqlQuery)
	chassisNumber := ""
	//err := Db.Select(&chassisNumber, sqlQuery, RecordNumber)
	err := Db.Get(&chassisNumber, sqlQuery, RecordNumber)
	return chassisNumber, err
}

func GetWIPRecords(Loc string, WIPNumber string) ([]*WIPRecord, error) {
	var WIPRecords []*WIPRecord
	// select WIPNumber, OrderQuantity, PartNumber, OrderStatus, PartsDiscountCode
	sqlQuery := fmt.Sprintf(`select WIPNumber, OrderQuantity, PartNumber
								from SO_%s_PartsLines
								where WIPNumber= ?
								order by LineNumber`, Loc)

	err := Db.Select(&WIPRecords, sqlQuery, WIPNumber)

	return WIPRecords, err
}

func GetWIPAllRecords(Loc string, WIPNumber string) ([]*WIPAllRecord, error) {
	var WIPAllRecords []*WIPAllRecord
	// select WIPNumber, OrderQuantity, PartNumber, OrderStatus, PartsDiscountCode
	sqlQuery := fmt.Sprintf(`
SELECT ll."LabourTypeCode" "LineType", ll.ActualLineNoSort, ll.RTSCode, ll."Description", ll.AllowedTime, ll.RatePerHour "SellingPrice"  from SO_%s_LabourLines ll where (ll.WIPNumber=?) AND (ll.InvoiceStatus<>'X')  
UNION
SELECT 'P' "LineType", ActualLineNoSort, PartNumber,"Description", OrderQuantity, SellingPrice  FROM SO_%s_PartsLines  WHERE (WIPNumber=?) AND (OrderStatus<>'D')AND (InvoiceStatus<>'X')
`, Loc, Loc)

	err := Db.Select(&WIPAllRecords, sqlQuery, WIPNumber, WIPNumber)

	for _, record := range WIPAllRecords {
		record.Description = DecodeWindows1254(record.Description)
	}
	// 	ii.CustCompanyName = DecodeWindows1254(ii.CustCompanyName)

	return WIPAllRecords, err
}

// GetGoodsReceiptLines returns the received parts of a goods receipt number,
// with the same filter and order as Autoline report F70. Loc becomes part of
// the table name, so callers must validate it.
func GetGoodsReceiptLines(ctx context.Context, Loc string, GoodsReceivedNo string) ([]GoodsReceiptLine, error) {
	var lines []GoodsReceiptLine
	sqlQuery := fmt.Sprintf(`select PurchaseOrderNo, PartNumber, QuantityReceived, PurchasePriceEach
								from PC_%s_PurchaseTransactions
								where GoodsReceivedNo= ? and QuantityReceived > 0
								order by PurchaseOrderNo desc, PartNumberPacked`, Loc)
	err := Db.SelectContext(ctx, &lines, sqlQuery, GoodsReceivedNo)
	return lines, err
}
