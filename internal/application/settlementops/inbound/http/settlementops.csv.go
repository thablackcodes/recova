package settlementopshttp

import (
	"encoding/csv"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"

	"recova/internal/api/responses"
	"recova/internal/domain/settlementops"
	"recova/internal/shared/authctx"
)

func (h *Handler) ReconcileCSV(ctx *gin.Context) {
	provider := strings.TrimSpace(ctx.Query("provider"))
	if provider == "" {
		responses.Error(ctx, http.StatusBadRequest, fmt.Errorf("provider query parameter is required"))
		return
	}
	file, err := ctx.FormFile("file")
	if err != nil {
		responses.Error(ctx, http.StatusBadRequest, fmt.Errorf("file form field is required: %w", err))
		return
	}
	f, err := file.Open()
	if err != nil {
		responses.Error(ctx, http.StatusBadRequest, err)
		return
	}
	defer f.Close()
	rows, err := parseReconciliationCSV(f)
	if err != nil {
		responses.Error(ctx, http.StatusBadRequest, err)
		return
	}
	if len(rows) == 0 {
		responses.Error(ctx, http.StatusBadRequest, fmt.Errorf("no reconciliation rows found"))
		return
	}
	id := authctx.MerchantID(ctx)
	v, err := h.service.Reconcile(ctx, id, id, provider, rows)
	if err != nil {
		responses.Error(ctx, http.StatusBadRequest, err)
		return
	}
	ctx.JSON(http.StatusCreated, v)
}

func parseReconciliationCSV(r io.Reader) ([]settlementops.ReconciliationRow, error) {
	reader := csv.NewReader(r)
	reader.FieldsPerRecord = -1
	header, err := reader.Read()
	if err != nil {
		return nil, fmt.Errorf("read csv header: %w", err)
	}
	idx := map[string]int{}
	for i, h := range header {
		idx[normalizeHeader(h)] = i
	}
	refCol := firstPresent(idx, "reference", "provider_reference", "transaction_reference", "trxref")
	if refCol < 0 {
		return nil, fmt.Errorf("csv must include a reference column")
	}
	amountCol := firstPresent(idx, "amount_minor", "amount", "amount_naira", "value")
	currencyCol := firstPresent(idx, "currency")
	feeCol := firstPresent(idx, "fee_minor", "fee", "fees")
	statusCol := firstPresent(idx, "status", "transaction_status")

	var out []settlementops.ReconciliationRow
	for {
		rec, err := reader.Read()
		if err == io.EOF {
			break
		}
		if err != nil {
			return nil, fmt.Errorf("read csv row: %w", err)
		}
		ref := strings.TrimSpace(cell(rec, refCol))
		if ref == "" {
			continue
		}
		row := settlementops.ReconciliationRow{Reference: ref}
		if amountCol >= 0 {
			row.AmountMinor = parseMoneyMinor(cell(rec, amountCol))
		}
		if currencyCol >= 0 {
			row.Currency = strings.ToUpper(strings.TrimSpace(cell(rec, currencyCol)))
		}
		if feeCol >= 0 {
			row.FeeMinor = parseMoneyMinor(cell(rec, feeCol))
		}
		if statusCol >= 0 {
			row.Status = strings.TrimSpace(cell(rec, statusCol))
		}
		out = append(out, row)
	}
	return out, nil
}

func normalizeHeader(h string) string {
	h = strings.ToLower(strings.TrimSpace(h))
	h = strings.ReplaceAll(h, " ", "_")
	h = strings.ReplaceAll(h, "-", "_")
	return h
}

func firstPresent(idx map[string]int, names ...string) int {
	for _, n := range names {
		if i, ok := idx[n]; ok {
			return i
		}
	}
	return -1
}

func cell(rec []string, i int) string {
	if i < 0 || i >= len(rec) {
		return ""
	}
	return rec[i]
}

func parseMoneyMinor(s string) int64 {
	s = strings.TrimSpace(strings.ReplaceAll(s, ",", ""))
	if s == "" {
		return 0
	}
	if !strings.Contains(s, ".") {
		v, err := strconv.ParseInt(s, 10, 64)
		if err != nil {
			return 0
		}
		return v
	}
	f, err := strconv.ParseFloat(s, 64)
	if err != nil {
		return 0
	}
	return int64(f*100 + 0.5)
}
