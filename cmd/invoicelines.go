package main

import (
	"errors"
	"net/http"
	"strings"

	"AutolineAssist/internal/compare"
	"AutolineAssist/internal/invoice"

	"github.com/labstack/echo/v5"
	log "github.com/sirupsen/logrus"
)

type invoiceLine struct {
	invoice.Line
	Key       string  `json:"key"`
	UnitPrice float64 `json:"unitPrice"`
}

type invoiceLinesResponse struct {
	Invoice  *invoice.Invoice `json:"invoiceInfo"`
	Lines    []invoiceLine    `json:"lines"`
	Quantity float64          `json:"quantity"`
	Amount   float64          `json:"amount"`
}

// invoiceLines lists the lines of a supplier invoice without using Autoline:
// GET /api/invoicelines?ettn=<uuid>
func invoiceLines(ctx *echo.Context) error {
	ettn := strings.TrimSpace(ctx.QueryParam("ettn"))
	if !ettnPattern.MatchString(ettn) {
		return apiError(ctx, http.StatusBadRequest, "invalid_input", "ettn is invalid", nil)
	}
	cfg, err := invoice.LoadConfig(configFile)
	if err != nil {
		log.Errorf("error loading [edoc] from %s: %v", configFile, err)
		return apiError(ctx, http.StatusServiceUnavailable, "not_configured", "e-document integrator is not configured", err)
	}
	inv, err := cfg.Fetch(ctx.Request().Context(), ettn)
	if errors.Is(err, invoice.ErrNotFound) {
		return apiError(ctx, http.StatusNotFound, "invoice_not_found", "invoice not found", nil)
	}
	if err != nil {
		log.Errorf("error retrieving invoice %s: %v", ettn, err)
		return apiError(ctx, http.StatusBadGateway, "integrator", "invoice could not be retrieved", err)
	}

	res := invoiceLinesResponse{Invoice: inv, Lines: []invoiceLine{}}
	for _, l := range inv.Lines {
		res.Lines = append(res.Lines, invoiceLine{Line: l, Key: compare.InvoiceKey(l), UnitPrice: l.UnitPrice()})
		res.Quantity += l.Quantity
		res.Amount += l.Amount
	}
	res.Amount = round2(res.Amount)
	return ctx.JSON(http.StatusOK, res)
}
