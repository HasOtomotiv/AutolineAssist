package main

import (
	"errors"
	"net/http"
	"regexp"
	"strings"

	"AutolineAssist/internal/compare"
	"AutolineAssist/internal/db"
	"AutolineAssist/internal/invoice"

	"github.com/labstack/echo/v5"
	log "github.com/sirupsen/logrus"
)

const edocConfigFile = "edoc.toml"

var (
	locPattern  = regexp.MustCompile(`^[0-9]{2}$`)
	grnPattern  = regexp.MustCompile(`^[0-9A-Za-z/_-]{1,14}$`)
	ettnPattern = regexp.MustCompile(`^[0-9A-Fa-f]{8}(-[0-9A-Fa-f]{4}){3}-[0-9A-Fa-f]{12}$`)
)

type compareResponse struct {
	Invoice *invoice.Invoice `json:"invoiceInfo"`
	compare.Result
}

func compareError(ctx *echo.Context, status int, code, message string) error {
	return ctx.JSON(status, map[string]string{"code": code, "message": message})
}

// invoiceCompare compares a goods receipt with a supplier invoice:
// GET /api/invoicecompare?loc=15&grn=485753&ettn=<uuid>
func invoiceCompare(ctx *echo.Context) error {
	loc := strings.TrimSpace(ctx.QueryParam("loc"))
	grn := strings.TrimSpace(ctx.QueryParam("grn"))
	ettn := strings.TrimSpace(ctx.QueryParam("ettn"))
	if !locPattern.MatchString(loc) || !grnPattern.MatchString(grn) || !ettnPattern.MatchString(ettn) {
		return compareError(ctx, http.StatusBadRequest, "invalid_input", "loc, grn or ettn is invalid")
	}

	// Read on every request, so account changes need no restart.
	cfg, err := invoice.LoadConfig(edocConfigFile)
	if err != nil {
		log.Errorf("error loading %s: %v", edocConfigFile, err)
		return compareError(ctx, http.StatusServiceUnavailable, "not_configured", "e-document integrator is not configured")
	}

	reqCtx := ctx.Request().Context()
	lines, err := db.GetGoodsReceiptLines(reqCtx, loc, grn)
	if err != nil {
		log.Errorf("error retrieving goods receipt %s/%s: %v", loc, grn, err)
		return compareError(ctx, http.StatusInternalServerError, "database", "goods receipt could not be read")
	}
	if len(lines) == 0 {
		return compareError(ctx, http.StatusNotFound, "grn_not_found", "goods receipt not found")
	}

	inv, err := cfg.Fetch(reqCtx, ettn)
	if errors.Is(err, invoice.ErrNotFound) {
		return compareError(ctx, http.StatusNotFound, "invoice_not_found", "invoice not found")
	}
	if err != nil {
		log.Errorf("error retrieving invoice %s: %v", ettn, err)
		return compareError(ctx, http.StatusBadGateway, "integrator", "invoice could not be retrieved")
	}
	return ctx.JSON(http.StatusOK, compareResponse{Invoice: inv, Result: compare.Compare(lines, inv)})
}
