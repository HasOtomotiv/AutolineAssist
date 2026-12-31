package db

import (
	"bytes"
	"context"
	"database/sql"
	"errors"
	"fmt"
	"regexp"

	"github.com/jmoiron/sqlx"
	"golang.org/x/text/encoding/charmap"

	"strings"
	"time"

	log "github.com/sirupsen/logrus"
)

type DB = sqlx.DB

var Db *DB

// slowQuery is the duration from which a query is logged as a warning.
const slowQuery = 5 * time.Second

// logQuery writes an executed query on one line, so it can be copied into
// another SQL tool. Normal queries are logged at debug level, failed and slow
// ones above it.
func logQuery(query string, args []any, start time.Time, rows int, err error) {
	elapsed := time.Since(start)
	entry := log.WithFields(log.Fields{
		"args": fmt.Sprint(args...),
		"rows": rows,
		"ms":   elapsed.Milliseconds(),
	})
	text := "SQL: " + strings.Join(strings.Fields(query), " ")
	switch {
	// No row is a normal answer; a cancelled query means that the user left.
	case err != nil && !errors.Is(err, sql.ErrNoRows) && !errors.Is(err, context.Canceled):
		entry.WithError(err).Log(ErrorLevel(err), text)
	case elapsed >= slowQuery:
		entry.Warn("slow " + text)
	default:
		entry.Debug(text)
	}
}

// rowCount is the number of rows of a single-row query.
func rowCount(err error) int {
	if err != nil {
		return 0
	}
	return 1
}

// selectRows runs a query that returns a list and logs it.
func selectRows[T any](ctx context.Context, dest *[]T, query string, args ...any) error {
	start := time.Now()
	err := Db.SelectContext(ctx, dest, query, args...)
	logQuery(query, args, start, len(*dest), err)
	return err
}

func DecodeWindows1254(str string) string {
	sr := strings.NewReader(str)
	tr := charmap.Windows1254.NewDecoder().Reader(sr)
	buf := new(bytes.Buffer)
	buf.ReadFrom(tr)
	return buf.String()
}

func GetInvoiceInfo(DocNumber string) (EInvoiceInfo, error) {

	ii := EInvoiceInfo{}

	sqlQuery := `select top 1 UniqueDocRef, InvoiceID, CustCompanyName, PostingDate, UniqueDocKey, WIPNumber, InvoiceTotal, ReceiverEmail 
								from CS_TR_EINVOICEHEADER 
								where InvoiceID<>'' and UniqueDocKey=? and PostingDate>='2019/01/01'`
	start := time.Now()
	err := Db.QueryRowx(sqlQuery, DocNumber).StructScan(&ii)
	logQuery(sqlQuery, []any{DocNumber}, start, rowCount(err), err)

	if err != nil {
		return ii, err
	}

	ii.CustCompanyName = DecodeWindows1254(ii.CustCompanyName)

	return ii, err
}

func GetPORecords(Loc string, PONumber string) ([]*PORecord, error) {
	// select WIPLineOrPONo ,QuantityAdvised,QuantityReceived,QuantityRequired,CustomerOrderNo,CustomerCode ,PartNumber,AccountNumber,BINLocation
	var PORecords []*PORecord

	sqlQuery := fmt.Sprintf(`select WIPLineOrPONo, QuantityRequired, PartNumber, HeaderLogMagic001 from PC_%s_PurchaseTransactions where PurchaseOrderNo= ? order by PartNumberPacked`, Loc)
	err := selectRows(context.Background(), &PORecords, sqlQuery, PONumber)

	return PORecords, err
}

func GetChassisNumber(Loc string, RecordNumber int32) (string, error) {
	// select ChassisNumber from SO_10_HeaderLog where RecordNumber=4791348
	sqlQuery := fmt.Sprintf(`select ChassisNumber from SO_%s_HeaderLog where RecordNumber= ?`, Loc)
	chassisNumber := ""
	//err := Db.Select(&chassisNumber, sqlQuery, RecordNumber)
	start := time.Now()
	err := Db.Get(&chassisNumber, sqlQuery, RecordNumber)
	logQuery(sqlQuery, []any{RecordNumber}, start, rowCount(err), err)
	return chassisNumber, err
}

func GetWIPRecords(Loc string, WIPNumber string) ([]*WIPRecord, error) {
	var WIPRecords []*WIPRecord
	// select WIPNumber, OrderQuantity, PartNumber, OrderStatus, PartsDiscountCode
	sqlQuery := fmt.Sprintf(`select WIPNumber, OrderQuantity, PartNumber
								from SO_%s_PartsLines
								where WIPNumber= ?
								order by LineNumber`, Loc)

	err := selectRows(context.Background(), &WIPRecords, sqlQuery, WIPNumber)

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

	err := selectRows(context.Background(), &WIPAllRecords, sqlQuery, WIPNumber, WIPNumber)

	for _, record := range WIPAllRecords {
		record.Description = DecodeWindows1254(record.Description)
	}
	// 	ii.CustCompanyName = DecodeWindows1254(ii.CustCompanyName)

	return WIPAllRecords, err
}

var (
	locPattern = regexp.MustCompile(`^[0-9]{2}$`)
	grnPattern = regexp.MustCompile(`^[0-9A-Za-z/_-]{1,14}$`)
	numPattern = regexp.MustCompile(`^[0-9]+$`)
)

// GetGoodsReceiptLines returns the received parts of a goods receipt number,
// with the same filter and order as Autoline report F70.
//
// With a bound parameter for GoodsReceivedNo, a character column, the KISAM ODBC
// driver returned no rows where the literal query did. The value is therefore written into the
// query, which is safe only because both arguments are checked here first.
func GetGoodsReceiptLines(ctx context.Context, Loc string, GoodsReceivedNo string) ([]GoodsReceiptLine, error) {
	if !locPattern.MatchString(Loc) || !grnPattern.MatchString(GoodsReceivedNo) {
		return nil, fmt.Errorf("invalid company code %q or goods receipt number %q", Loc, GoodsReceivedNo)
	}
	lines, err := selectGoodsReceipt(ctx, Loc, "'"+GoodsReceivedNo+"'")
	if err == nil && len(lines) == 0 && numPattern.MatchString(GoodsReceivedNo) {
		// A numeric comparison also matches values stored with padding.
		lines, err = selectGoodsReceipt(ctx, Loc, GoodsReceivedNo)
	}
	return lines, err
}

func selectGoodsReceipt(ctx context.Context, loc, grnLiteral string) ([]GoodsReceiptLine, error) {
	var lines []GoodsReceiptLine
	sqlQuery := fmt.Sprintf(`select PurchaseOrderNo, PartNumber, QuantityReceived, PurchasePriceEach
								from PC_%s_PurchaseTransactions
								where GoodsReceivedNo = %s and QuantityReceived > 0
								order by PurchaseOrderNo desc, PartNumberPacked`, loc, grnLiteral)
	err := selectRows(ctx, &lines, sqlQuery)
	return lines, err
}
