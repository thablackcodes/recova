package exportshttp

import (
	"encoding/csv"
	"fmt"
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"

	"recova/internal/api/responses"
	"recova/internal/application/exports"
	"recova/internal/shared/authctx"
)

type Handler struct{ service exports.ExportService }

func NewHandler(s exports.ExportService) *Handler { return &Handler{service: s} }

func (h *Handler) LedgerCSV(ctx *gin.Context) {
	limit, offset := pageWindow(ctx)
	items, err := h.service.Ledger(ctx, authctx.MerchantID(ctx), limit, offset)
	if err != nil {
		responses.Error(ctx, http.StatusInternalServerError, err.Error())
		return
	}
	writeCSV(ctx, "ledger.csv",
		[]string{"id", "provider", "entry_type", "direction", "amount_minor", "currency", "reference", "created_at"},
		func(w *csv.Writer) error {
			for _, e := range items {
				if err := w.Write([]string{
					e.ID, e.Provider, e.EntryType, e.Direction, strconv.FormatInt(e.AmountMinor, 10),
					e.Currency, e.Reference, formatTime(e.CreatedAt),
				}); err != nil {
					return err
				}
			}
			return nil
		})
}

func (h *Handler) DeliveriesCSV(ctx *gin.Context) {
	limit, offset := pageWindow(ctx)
	items, err := h.service.Deliveries(ctx, authctx.MerchantID(ctx), limit, offset)
	if err != nil {
		responses.Error(ctx, http.StatusInternalServerError, err.Error())
		return
	}
	writeCSV(ctx, "inbound-deliveries.csv",
		[]string{"id", "provider", "received_at", "event_type", "event_id", "signature_present", "signature_valid", "outcome", "duplicate", "body_sha256", "body_size"},
		func(w *csv.Writer) error {
			for _, d := range items {
				if err := w.Write([]string{
					d.ID, d.Provider, formatTime(d.ReceivedAt), d.EventType, d.ProviderEventID,
					strconv.FormatBool(d.SignaturePresent), strconv.FormatBool(d.SignatureValid), d.Outcome,
					strconv.FormatBool(d.Duplicate), d.BodySHA256, strconv.Itoa(d.BodySize),
				}); err != nil {
					return err
				}
			}
			return nil
		})
}

func (h *Handler) IncidentsCSV(ctx *gin.Context) {
	limit, _ := pageWindow(ctx)
	items, err := h.service.Incidents(ctx, authctx.MerchantID(ctx), ctx.Query("status"), limit)
	if err != nil {
		responses.Error(ctx, http.StatusInternalServerError, err.Error())
		return
	}
	writeCSV(ctx, "incidents.csv",
		[]string{"id", "kind", "severity", "status", "provider", "subject_type", "subject_id", "occurrences", "title", "created_at", "resolved_at"},
		func(w *csv.Writer) error {
			for _, i := range items {
				resolved := ""
				if i.ResolvedAt != nil {
					resolved = formatTime(*i.ResolvedAt)
				}
				if err := w.Write([]string{
					i.ID, i.Kind, i.Severity, i.Status, i.Provider,
					i.SubjectType, i.SubjectID, strconv.FormatInt(int64(i.Occurrences), 10), i.Title,
					formatTime(i.CreatedAt), resolved,
				}); err != nil {
					return err
				}
			}
			return nil
		})
}

func pageWindow(ctx *gin.Context) (limit, offset int) {
	limit, _ = strconv.Atoi(ctx.DefaultQuery("limit", "5000"))
	offset, _ = strconv.Atoi(ctx.DefaultQuery("offset", "0"))
	return limit, offset
}

func formatTime(t time.Time) string { return t.UTC().Format("2006-01-02T15:04:05Z07:00") }

func writeCSV(ctx *gin.Context, filename string, header []string, rows func(*csv.Writer) error) {
	ctx.Header("Content-Type", "text/csv; charset=utf-8")
	ctx.Header("Content-Disposition", fmt.Sprintf("attachment; filename=%q", filename))
	w := csv.NewWriter(ctx.Writer)
	if err := w.Write(header); err != nil {
		return
	}
	if err := rows(w); err != nil {
		return
	}
	w.Flush()
}
