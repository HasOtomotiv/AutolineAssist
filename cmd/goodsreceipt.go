package main

import (
	"math"
	"net/http"
	"strings"

	"AutolineAssist/internal/compare"
	"AutolineAssist/internal/db"

	"github.com/labstack/echo/v5"
	log "github.com/sirupsen/logrus"
)

type goodsReceiptLine struct {
	Key        string  `json:"key"`
	OrderNo    int64   `json:"orderNo"`
	PartNumber string  `json:"partNumber"`
	Quantity   float64 `json:"quantity"`
	UnitPrice  float64 `json:"unitPrice"`
	Amount     float64 `json:"amount"`
}

type goodsReceiptResponse struct {
	Lines    []goodsReceiptLine `json:"lines"`
	Quantity float64            `json:"quantity"`
	Amount   float64            `json:"amount"`
}

func round2(v float64) float64 { return math.Round(v*100) / 100 }

// goodsReceipt lists the parts of a goods receipt like Autoline report F70:
// GET /api/goodsreceipt?loc=15&grn=485753
func goodsReceipt(ctx *echo.Context) error {
	loc := strings.TrimSpace(ctx.QueryParam("loc"))
	grn := strings.TrimSpace(ctx.QueryParam("grn"))
	if !locPattern.MatchString(loc) || !grnPattern.MatchString(grn) {
		return apiError(ctx, http.StatusBadRequest, "invalid_input", "loc or grn is invalid", nil)
	}
	lines, err := db.GetGoodsReceiptLines(ctx.Request().Context(), loc, grn)
	if err != nil {
		log.StandardLogger().Logf(db.ErrorLevel(err), "error retrieving goods receipt %s/%s: %v", loc, grn, err)
		return apiError(ctx, http.StatusInternalServerError, "database", "goods receipt could not be read", err)
	}
	if len(lines) == 0 {
		return apiError(ctx, http.StatusNotFound, "grn_not_found", "goods receipt not found", nil)
	}

	var res goodsReceiptResponse
	for _, l := range lines {
		// Multiply the unrounded price, then round, as F70 does.
		amount := round2(l.UnitPrice * l.Quantity)
		res.Lines = append(res.Lines, goodsReceiptLine{
			Key:        compare.Key(l.PartNumber),
			OrderNo:    int64(l.PurchaseOrderNo),
			PartNumber: strings.TrimSpace(l.PartNumber),
			Quantity:   l.Quantity,
			UnitPrice:  l.UnitPrice,
			Amount:     amount,
		})
		res.Quantity += l.Quantity
		res.Amount += amount
	}
	res.Amount = round2(res.Amount)
	return ctx.JSON(http.StatusOK, res)
}
