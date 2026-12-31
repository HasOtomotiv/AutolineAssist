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

var (
	locPattern  = regexp.MustCompile(`^[0-9]{2}$`)
	grnPattern  = regexp.MustCompile(`^[0-9A-Za-z/_-]{1,14}$`)
	ettnPattern = regexp.MustCompile(`^[0-9A-Fa-f]{8}(-[0-9A-Fa-f]{4}){3}-[0-9A-Fa-f]{12}$`)
)

type compareResponse struct {
	Invoice *invoice.Invoice `json:"invoiceInfo"`
	compare.Result
}

// apiError answers with a code for the UI. The text of cause, if there is one,
// is sent as detail and shown to the user.
func apiError(ctx *echo.Context, status int, code, message string, cause error) error {
	body := map[string]string{"code": code, "message": message}
	if cause != nil {
		body["detail"] = strings.TrimSpace(cause.Error())
	}
	return ctx.JSON(status, body)
}

// invoiceCompare compares a goods receipt with a supplier invoice:
// GET /api/invoicecompare?loc=15&grn=485753&ettn=<uuid>
func invoiceCompare(ctx *echo.Context) error {
	loc := strings.TrimSpace(ctx.QueryParam("loc"))
	grn := strings.TrimSpace(ctx.QueryParam("grn"))
	ettn := strings.TrimSpace(ctx.QueryParam("ettn"))
	if !locPattern.MatchString(loc) || !grnPattern.MatchString(grn) || !ettnPattern.MatchString(ettn) {
		return apiError(ctx, http.StatusBadRequest, "invalid_input", "loc, grn or ettn is invalid", nil)
	}

	// Read on every request, so account changes need no restart.
	cfg, err := invoice.LoadConfig(configFile)
	if err != nil {
		log.Errorf("error loading [edoc] from %s: %v", configFile, err)
		return apiError(ctx, http.StatusServiceUnavailable, "not_configured", "e-document integrator is not configured", err)
	}

	reqCtx := ctx.Request().Context()
	lines, err := db.GetGoodsReceiptLines(reqCtx, loc, grn)
	if err != nil {
		log.StandardLogger().Logf(db.ErrorLevel(err), "error retrieving goods receipt %s/%s: %v", loc, grn, err)
		return apiError(ctx, http.StatusInternalServerError, "database", "goods receipt could not be read", err)
	}
	if len(lines) == 0 {
		return apiError(ctx, http.StatusNotFound, "grn_not_found", "goods receipt not found", nil)
	}

	inv, err := cfg.Fetch(reqCtx, ettn)
	if errors.Is(err, invoice.ErrNotFound) {
		return apiError(ctx, http.StatusNotFound, "invoice_not_found", "invoice not found", nil)
	}
	if err != nil {
		log.Errorf("error retrieving invoice %s: %v", ettn, err)
		return apiError(ctx, http.StatusBadGateway, "integrator", "invoice could not be retrieved", err)
	}
	return ctx.JSON(http.StatusOK, compareResponse{Invoice: inv, Result: compare.Compare(lines, inv)})
}
