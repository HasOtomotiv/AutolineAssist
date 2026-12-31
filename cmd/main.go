package main

import (
	"AutolineAssist/internal/db"
	"AutolineAssist/webui"
	"context"
	"database/sql"
	"errors"
	"fmt"
	"log/slog"
	"net"
	"net/http"
	"os"
	"os/signal"
	"runtime/debug"
	"strings"
	"syscall"

	"github.com/BurntSushi/toml"
	_ "github.com/alexbrainman/odbc"
	"github.com/labstack/echo/v5"
	"github.com/labstack/echo/v5/middleware"
	log "github.com/sirupsen/logrus"
)

// configFile also has the [edoc] section, which is read by package invoice.
const configFile = "autolineassist.toml"

// basePath is the URL path of the application. It must match "base" in
// webui/vite.config.ts.
const basePath = "/AutolineAssist"

type Config struct {
	AutolineDS string
	Port       uint32
	// LogLevel is "info" or "debug", see setup.md.
	LogLevel string `toml:"log_level"`
}

func Right(str string, num int) string {
	if num <= 0 {
		return ``
	}
	max := len(str)
	if num > max {
		num = max
	}
	num = max - num
	return str[num:]
}

// einvoiceinfo answers with data = null when the document does not exist.
func einvoiceinfo(ctx *echo.Context) error {
	info, err := db.GetInvoiceInfo(ctx.Param("DocNumber"))
	if errors.Is(err, sql.ErrNoRows) {
		return ctx.JSON(http.StatusOK, map[string]any{"data": nil})
	}
	if err != nil {
		return apiError(ctx, http.StatusInternalServerError, "database", "invoice could not be read", err)
	}
	return ctx.JSON(http.StatusOK, map[string]any{"data": info})
}

// requireLoc rejects requests whose Loc is not a two-digit company code. Loc
// becomes part of the table name, so it must never reach the SQL unchecked.
func requireLoc(next echo.HandlerFunc) echo.HandlerFunc {
	return func(ctx *echo.Context) error {
		if !locPattern.MatchString(ctx.Param("Loc")) {
			return ctx.JSON(http.StatusBadRequest, map[string]string{"code": "invalid_input", "message": "Loc must be a two-digit company code"})
		}
		return next(ctx)
	}
}

func PORecords(ctx *echo.Context) (err error) {

	fileType := ctx.Param("Type")
	loc := ctx.Param("Loc")
	poNumber := ctx.Param("PONumber")

	poRecords, err := db.GetPORecords(loc, poNumber)
	if err != nil {
		log.StandardLogger().Logf(db.ErrorLevel(err), "error retrieving PORecords from DB, Error: %s", err.Error())
		return apiError(ctx, http.StatusInternalServerError, "database", "purchase order could not be read", err)
	}
	if len(poRecords) == 0 {
		return apiError(ctx, http.StatusNotFound, "not_found", "purchase order not found or without parts", nil)
	}

	soStr := ""

	chassisNumbers := make(map[int32]string)
	for _, poRecord := range poRecords {
		if strings.TrimSpace(poRecord.PartNumber) == "" {
			continue // a line without a part cannot be ordered
		}
		headerLogMagic := poRecord.HeaderLogMagic
		chassisNumber := ""
		if headerLogMagic > 0 {
			if _, ok := chassisNumbers[headerLogMagic]; !ok {
				chassisNumber, err = db.GetChassisNumber(loc, headerLogMagic)
				log.Tracef("chassisNumber: %s, headerLogMagic: %v\n", chassisNumber, headerLogMagic)
				if len(chassisNumber) < 17 {
					chassisNumber = ""
				}
				if len(chassisNumber) > 17 {
					chassisNumber = chassisNumber[:17]
				}
				if err != nil {
					chassisNumber = ""
					if !errors.Is(err, sql.ErrNoRows) {
						log.StandardLogger().Logf(db.ErrorLevel(err), "error retrieving chassis number from DB, Error: %s", err.Error())
					}
				} else {
					chassisNumbers[headerLogMagic] = chassisNumber
				}
			} else {
				chassisNumber = chassisNumbers[headerLogMagic]
			}
		}
		log.Tracef("chassisNumber: %s, headerLogMagic: %v\n", chassisNumber, headerLogMagic)

		partNumber := strings.TrimPrefix(strings.TrimPrefix(strings.TrimSpace(poRecord.PartNumber), "M"), "D")
		partNumber = strings.Replace(partNumber, " ", "", -1)
		partNumber = strings.Replace(partNumber, "/", "", -1)

		if fileType == "csv" {
			soStr = soStr + fmt.Sprintf("%s;%.0f;%s;%.6s\r\n", partNumber, poRecord.QuantityRequired, chassisNumber, fmt.Sprintf("%.0f", poRecord.WIPLineOrPONo))
		}
		if fileType == "so" {
			soStr = soStr + fmt.Sprintf("%s\t%.0f\t%.0f\n", partNumber, poRecord.QuantityRequired, poRecord.WIPLineOrPONo)
		}
		if fileType == "xfr" {
			soStr = soStr + fmt.Sprintf("%s||%03.0f|||\n", partNumber, poRecord.QuantityRequired)
		}
	}
	clear(chassisNumbers)
	soHederStr := ""
	if fileType == "xfr" {
		soHederStr = "Assist.XFR|AutolineAssist||\n"
	}
	if fileType == "csv" {
		soHederStr = "Part Number;Quantity;Vin Number;PO item\r\n"
	}

	return ctx.Blob(http.StatusOK, "text/csv", []byte(soHederStr+soStr))
}

func WIPRecords(ctx *echo.Context) (err error) {
	fileType := ctx.Param("Type")
	loc := ctx.Param("Loc")
	wipNumber := ctx.Param("WIPNumber")

	wipRecords, err := db.GetWIPRecords(loc, wipNumber)
	if err != nil {
		log.StandardLogger().Logf(db.ErrorLevel(err), "error retrieving WIPRecords from DB, Error: %s", err.Error())
		return apiError(ctx, http.StatusInternalServerError, "database", "WIP could not be read", err)
	}
	if len(wipRecords) == 0 {
		return apiError(ctx, http.StatusNotFound, "not_found", "WIP not found or without parts", nil)
	}

	soStr := ""
	if fileType == "so" {
		for _, wipRecord := range wipRecords {
			partNumber := strings.Replace(wipRecord.PartNumber, "M", "", -1)
			partNumber = strings.Replace(partNumber, " ", "", -1)
			partNumber = strings.Replace(partNumber, "/", "", -1)
			soStr = soStr + fmt.Sprintf("%s\t%.0f\t%.0f\n", partNumber, wipRecord.OrderQuantity, wipRecord.WIPNumber)
		}
	}
	if fileType == "csv" {
		soStr = "Part Number;Quantity;PO item\r\n"

		for _, wipRecord := range wipRecords {
			partNumber := strings.Replace(wipRecord.PartNumber, "M", "", -1)
			partNumber = strings.Replace(partNumber, " ", "", -1)
			partNumber = strings.Replace(partNumber, "/", "", -1)
			soStr = soStr + fmt.Sprintf("%s;%.0f;%s\r\n", partNumber, wipRecord.OrderQuantity, Right(fmt.Sprintf("%.0f", wipRecord.WIPNumber), 6))
		}
	}

	if fileType == "xfr" {
		soStr = "Assist.XFR|AutolineAssist||\n"
		for _, wipRecord := range wipRecords {
			partNumber := strings.Replace(wipRecord.PartNumber, "M", "", -1)
			partNumber = strings.Replace(partNumber, " ", "", -1)
			partNumber = strings.Replace(partNumber, "/", "", -1)
			soStr = soStr + fmt.Sprintf("%s||%03.0f|||\n", partNumber, wipRecord.OrderQuantity)
		}
	}

	return ctx.Blob(http.StatusOK, "text/csv", []byte(soStr))
}

func WIPALLRecords(ctx *echo.Context) (err error) {

	loc := ctx.Param("Loc")
	wipNumber := ctx.Param("WIPNumber")

	wipAllRecords, err := db.GetWIPAllRecords(loc, wipNumber)
	if err != nil {
		log.StandardLogger().Logf(db.ErrorLevel(err), "error retrieving WIPRecords from DB, Error: %s", err.Error())
		return apiError(ctx, http.StatusInternalServerError, "database", "WIP could not be read", err)
	}

	return ctx.JSON(http.StatusOK, wipAllRecords)
}

func main() {
	if len(os.Args) > 1 {
		if err := serviceCommand(os.Args[1]); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		return
	}
	if isService() {
		runService()
		return
	}

	// Started by hand: everything goes to the console, also every query.
	cfg, err := loadConfig()
	if err != nil {
		log.Fatal(err)
	}
	level, err := parseLogLevel(cfg.LogLevel, log.DebugLevel)
	if err != nil {
		log.Fatal(err)
	}
	log.SetLevel(level)

	// Graceful shutdown on Ctrl+C / SIGTERM
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	if err := run(ctx, cfg, func() {}); err != nil {
		log.Fatal(err)
	}
}

func loadConfig() (Config, error) {
	var cfg Config
	if _, err := toml.DecodeFile(configFile, &cfg); err != nil {
		return cfg, fmt.Errorf("read %s: %w", configFile, err)
	}
	if cfg.Port == 0 {
		cfg.Port = 8080
	}
	return cfg, nil
}

// buildVersion is the git tag or commit that Go stamped into the exe.
func buildVersion() string {
	if info, ok := debug.ReadBuildInfo(); ok && info.Main.Version != "" {
		return info.Main.Version
	}
	return "unknown"
}

// run serves the application until ctx is cancelled. ready is called when the
// port is open.
func run(ctx context.Context, cfg Config, ready func()) error {
	webFiles, err := webui.Handler()
	if err != nil {
		return fmt.Errorf("embedded web files: %w", err)
	}

	db.Db, err = db.Open("odbc", cfg.AutolineDS)
	if err != nil {
		return fmt.Errorf("open ODBC: %w", err)
	}
	defer db.Db.Close()

	e := echo.New()
	e.Logger = slog.New(slog.NewTextHandler(log.StandardLogger().WriterLevel(log.DebugLevel), nil))
	// Middleware
	e.Use(requestLogger())
	e.Use(middleware.Recover())

	e.Use(middleware.CORSWithConfig(middleware.CORSConfig{
		// AllowCredentials is not set: Echo v5 rejects it together with the "*" origin
		// (browsers never accepted that combination either).
		AllowOrigins: []string{"*"},
		AllowHeaders: []string{echo.HeaderAuthorization, echo.HeaderOrigin, "Cache-Control", echo.HeaderXRequestedWith, echo.HeaderContentType, echo.HeaderAccept},
	}))

	api := e.Group(basePath + "/api")
	api.GET("/einvoiceinfo/:DocNumber", einvoiceinfo)
	api.GET("/getporecords/:Type/:Loc/:PONumber", PORecords, requireLoc)
	api.GET("/getwiprecords/:Type/:Loc/:WIPNumber", WIPRecords, requireLoc)
	api.GET("/getwipallrecords/:Loc/:WIPNumber", WIPALLRecords, requireLoc)
	api.GET("/goodsreceipt", goodsReceipt)
	api.GET("/invoicelines", invoiceLines)
	api.GET("/invoicecompare", invoiceCompare)

	e.GET(basePath+"/*", echo.WrapHandler(http.StripPrefix(basePath, webFiles)))
	// URL paths are case-sensitive; also accept the address typed in lower case.
	lower := strings.ToLower(basePath)
	for _, path := range []string{"/", basePath, lower, lower + "/"} {
		e.GET(path, func(ctx *echo.Context) error {
			return ctx.Redirect(http.StatusFound, basePath+"/")
		})
	}

	sc := echo.StartConfig{
		Address:    fmt.Sprintf(":%d", cfg.Port),
		HideBanner: true,
		HidePort:   true,
		ListenerAddrFunc: func(addr net.Addr) {
			log.WithFields(log.Fields{"version": buildVersion(), "address": addr.String() + basePath}).Info("server started")
			ready()
		},
	}
	if err := sc.Start(ctx, e); err != nil {
		return fmt.Errorf("HTTP server: %w", err)
	}
	return nil
}

// requestLogger logs requests at debug level, and unexpected errors such as a
// panic at error level.
func requestLogger() echo.MiddlewareFunc {
	return middleware.RequestLoggerWithConfig(middleware.RequestLoggerConfig{
		LogLatency:  true,
		LogRemoteIP: true,
		LogMethod:   true,
		LogURI:      true,
		LogStatus:   true,
		HandleError: true,
		LogValuesFunc: func(_ *echo.Context, v middleware.RequestLoggerValues) error {
			entry := log.WithFields(log.Fields{
				"method": v.Method, "uri": v.URI, "status": v.Status, "ip": v.RemoteIP, "ms": v.Latency.Milliseconds(),
			})
			if v.Error != nil && v.Status >= http.StatusInternalServerError {
				entry.WithError(v.Error).Error("request failed")
			} else {
				entry.Debug("request")
			}
			return nil
		},
	})
}
