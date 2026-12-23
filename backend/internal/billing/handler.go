package billing

import (
	"errors"
	"io"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"

	"hercules/backend/internal/shared/authctx"
	"hercules/backend/internal/shared/response"
)

type Handler struct {
	service *Service
}

func NewHandler(service *Service) *Handler {
	return &Handler{service: service}
}

func currentActor(c *gin.Context) (authctx.AuthUser, bool) {
	actor, ok := authctx.UserFromContext(c)
	if !ok {
		response.Error(c, http.StatusUnauthorized, "UNAUTHORIZED", "Authentication required")
		return authctx.AuthUser{}, false
	}
	return actor, true
}

// --- Config ---

func (h *Handler) GetConfig(c *gin.Context) {
	actor, ok := currentActor(c)
	if !ok {
		return
	}
	res, err := h.service.GetConfig(c.Request.Context(), actor)
	if err != nil {
		handleError(c, err)
		return
	}
	response.JSON(c, http.StatusOK, res)
}

func (h *Handler) UpdateConfig(c *gin.Context) {
	actor, ok := currentActor(c)
	if !ok {
		return
	}
	var req UpdateBillingConfigRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, "INVALID_JSON", "Invalid JSON body")
		return
	}
	res, err := h.service.UpdateConfig(c.Request.Context(), actor, req)
	if err != nil {
		handleError(c, err)
		return
	}
	response.JSON(c, http.StatusOK, res)
}

// --- Taxes ---

func (h *Handler) ListTaxes(c *gin.Context) {
	actor, ok := currentActor(c)
	if !ok {
		return
	}
	var actiu *bool
	if raw := c.Query("actiu"); raw != "" {
		b, err := strconv.ParseBool(raw)
		if err != nil {
			response.Error(c, http.StatusBadRequest, "VALIDATION_ERROR", "Invalid actiu filter")
			return
		}
		actiu = &b
	}
	items, err := h.service.ListTaxes(c.Request.Context(), actor, actiu)
	if err != nil {
		handleError(c, err)
		return
	}
	response.JSON(c, http.StatusOK, gin.H{"items": items})
}

func (h *Handler) CreateTax(c *gin.Context) {
	actor, ok := currentActor(c)
	if !ok {
		return
	}
	var req BillingTaxInput
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, "INVALID_JSON", "Invalid JSON body")
		return
	}
	res, err := h.service.CreateTax(c.Request.Context(), actor, req)
	if err != nil {
		handleError(c, err)
		return
	}
	response.JSON(c, http.StatusCreated, res)
}

func (h *Handler) UpdateTax(c *gin.Context) {
	actor, ok := currentActor(c)
	if !ok {
		return
	}
	var req BillingTaxInput
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, "INVALID_JSON", "Invalid JSON body")
		return
	}
	res, err := h.service.UpdateTax(c.Request.Context(), actor, c.Param("tax_id"), req)
	if err != nil {
		handleError(c, err)
		return
	}
	response.JSON(c, http.StatusOK, res)
}

func (h *Handler) UpdateTaxStatus(c *gin.Context) {
	actor, ok := currentActor(c)
	if !ok {
		return
	}
	var req StatusToggleRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, "INVALID_JSON", "Invalid JSON body")
		return
	}
	res, err := h.service.UpdateTaxStatus(c.Request.Context(), actor, c.Param("tax_id"), req)
	if err != nil {
		handleError(c, err)
		return
	}
	response.JSON(c, http.StatusOK, res)
}

// --- Series ---

func (h *Handler) ListSeries(c *gin.Context) {
	actor, ok := currentActor(c)
	if !ok {
		return
	}
	var f BillingSeriesFilter
	if t := c.Query("tipus"); t != "" {
		f.Tipus = &t
	}
	if y := c.Query("any_fiscal"); y != "" {
		if parsed, err := strconv.Atoi(y); err == nil {
			f.AnyFiscal = &parsed
		}
	}
	if a := c.Query("activa"); a != "" {
		if parsed, err := strconv.ParseBool(a); err == nil {
			f.Activa = &parsed
		}
	}
	items, err := h.service.ListSeries(c.Request.Context(), actor, f)
	if err != nil {
		handleError(c, err)
		return
	}
	response.JSON(c, http.StatusOK, gin.H{"items": items})
}

func (h *Handler) CreateSeries(c *gin.Context) {
	actor, ok := currentActor(c)
	if !ok {
		return
	}
	var req BillingSeriesInput
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, "INVALID_JSON", "Invalid JSON body")
		return
	}
	res, err := h.service.CreateSeries(c.Request.Context(), actor, req)
	if err != nil {
		handleError(c, err)
		return
	}
	response.JSON(c, http.StatusCreated, res)
}

func (h *Handler) UpdateSeries(c *gin.Context) {
	actor, ok := currentActor(c)
	if !ok {
		return
	}
	var req BillingSeriesInput
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, "INVALID_JSON", "Invalid JSON body")
		return
	}
	res, err := h.service.UpdateSeries(c.Request.Context(), actor, c.Param("series_id"), req)
	if err != nil {
		handleError(c, err)
		return
	}
	response.JSON(c, http.StatusOK, res)
}

func (h *Handler) UpdateSeriesStatus(c *gin.Context) {
	actor, ok := currentActor(c)
	if !ok {
		return
	}
	var req SeriesStatusToggleRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, "INVALID_JSON", "Invalid JSON body")
		return
	}
	res, err := h.service.UpdateSeriesStatus(c.Request.Context(), actor, c.Param("series_id"), req)
	if err != nil {
		handleError(c, err)
		return
	}
	response.JSON(c, http.StatusOK, res)
}

// --- Clients ---

func (h *Handler) ListClients(c *gin.Context) {
	actor, ok := currentActor(c)
	if !ok {
		return
	}
	f := BillingClientFilter{Search: c.Query("search"), Page: 1, PageSize: 20}
	if t := c.Query("tipus"); t != "" {
		f.Tipus = &t
	}
	if a := c.Query("actiu"); a != "" {
		if parsed, err := strconv.ParseBool(a); err == nil {
			f.Actiu = &parsed
		}
	}
	if p, err := strconv.Atoi(c.Query("page")); err == nil {
		f.Page = p
	}
	if ps, err := strconv.Atoi(c.Query("page_size")); err == nil {
		f.PageSize = ps
	}
	res, err := h.service.ListClients(c.Request.Context(), actor, f)
	if err != nil {
		handleError(c, err)
		return
	}
	response.JSON(c, http.StatusOK, res)
}

func (h *Handler) GetClient(c *gin.Context) {
	actor, ok := currentActor(c)
	if !ok {
		return
	}
	res, err := h.service.GetClient(c.Request.Context(), actor, c.Param("client_id"))
	if err != nil {
		handleError(c, err)
		return
	}
	response.JSON(c, http.StatusOK, res)
}

func (h *Handler) CreateClient(c *gin.Context) {
	actor, ok := currentActor(c)
	if !ok {
		return
	}
	var req BillingClientInput
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, "INVALID_JSON", "Invalid JSON body")
		return
	}
	res, err := h.service.CreateClient(c.Request.Context(), actor, req)
	if err != nil {
		handleError(c, err)
		return
	}
	response.JSON(c, http.StatusCreated, res)
}

func (h *Handler) UpdateClient(c *gin.Context) {
	actor, ok := currentActor(c)
	if !ok {
		return
	}
	var req BillingClientInput
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, "INVALID_JSON", "Invalid JSON body")
		return
	}
	res, err := h.service.UpdateClient(c.Request.Context(), actor, c.Param("client_id"), req)
	if err != nil {
		handleError(c, err)
		return
	}
	response.JSON(c, http.StatusOK, res)
}

func (h *Handler) UpdateClientStatus(c *gin.Context) {
	actor, ok := currentActor(c)
	if !ok {
		return
	}
	var req StatusToggleRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, "INVALID_JSON", "Invalid JSON body")
		return
	}
	res, err := h.service.UpdateClientStatus(c.Request.Context(), actor, c.Param("client_id"), req)
	if err != nil {
		handleError(c, err)
		return
	}
	response.JSON(c, http.StatusOK, res)
}

// --- Monthly grid ---

func (h *Handler) GetMonthlyGrid(c *gin.Context) {
	actor, ok := currentActor(c)
	if !ok {
		return
	}
	res, err := h.service.GetMonthlyGrid(c.Request.Context(), actor, c.Query("periode"))
	if err != nil {
		handleError(c, err)
		return
	}
	response.JSON(c, http.StatusOK, res)
}

func (h *Handler) GenerateMonthlyInvoices(c *gin.Context) {
	actor, ok := currentActor(c)
	if !ok {
		return
	}
	var req MonthlyBillingGenerateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, "INVALID_JSON", "Invalid JSON body")
		return
	}
	res, err := h.service.GenerateMonthlyInvoices(c.Request.Context(), actor, req)
	if err != nil {
		handleError(c, err)
		return
	}
	response.JSON(c, http.StatusOK, res)
}

// --- Invoices ---

func (h *Handler) ListInvoices(c *gin.Context) {
	actor, ok := currentActor(c)
	if !ok {
		return
	}
	f := InvoiceFilter{Search: c.Query("search"), Page: 1, PageSize: 20}
	if v := c.Query("estat"); v != "" {
		f.Estat = &v
	}
	if v := c.Query("tipus_factura"); v != "" {
		f.TipusFactura = &v
	}
	if v := c.Query("estat_cobrament"); v != "" {
		f.EstatCobrament = &v
	}
	if v := c.Query("serie_id"); v != "" {
		f.SerieID = &v
	}
	if v := c.Query("client_id"); v != "" {
		f.ClientID = &v
	}
	if v := c.Query("from"); v != "" {
		f.From = &v
	}
	if v := c.Query("to"); v != "" {
		f.To = &v
	}
	if p, err := strconv.Atoi(c.Query("page")); err == nil {
		f.Page = p
	}
	if ps, err := strconv.Atoi(c.Query("page_size")); err == nil {
		f.PageSize = ps
	}
	res, err := h.service.ListInvoices(c.Request.Context(), actor, f)
	if err != nil {
		handleError(c, err)
		return
	}
	response.JSON(c, http.StatusOK, res)
}

func (h *Handler) GetInvoice(c *gin.Context) {
	actor, ok := currentActor(c)
	if !ok {
		return
	}
	res, err := h.service.GetInvoice(c.Request.Context(), actor, c.Param("invoice_id"))
	if err != nil {
		handleError(c, err)
		return
	}
	response.JSON(c, http.StatusOK, res)
}

func (h *Handler) CreateInvoice(c *gin.Context) {
	actor, ok := currentActor(c)
	if !ok {
		return
	}
	var req InvoiceCreateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, "INVALID_JSON", "Invalid JSON body")
		return
	}
	res, err := h.service.CreateInvoice(c.Request.Context(), actor, req)
	if err != nil {
		handleError(c, err)
		return
	}
	response.JSON(c, http.StatusCreated, res)
}

func (h *Handler) UpdateInvoice(c *gin.Context) {
	actor, ok := currentActor(c)
	if !ok {
		return
	}
	var req InvoiceUpdateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, "INVALID_JSON", "Invalid JSON body")
		return
	}
	res, err := h.service.UpdateInvoice(c.Request.Context(), actor, c.Param("invoice_id"), req)
	if err != nil {
		handleError(c, err)
		return
	}
	response.JSON(c, http.StatusOK, res)
}

func (h *Handler) DeleteDraftInvoice(c *gin.Context) {
	actor, ok := currentActor(c)
	if !ok {
		return
	}
	confirm, _ := strconv.ParseBool(c.Query("confirm"))
	if err := h.service.DeleteDraftInvoice(c.Request.Context(), actor, c.Param("invoice_id"), confirm); err != nil {
		handleError(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}

func (h *Handler) IssueInvoice(c *gin.Context) {
	actor, ok := currentActor(c)
	if !ok {
		return
	}
	res, err := h.service.IssueInvoice(c.Request.Context(), actor, c.Param("invoice_id"))
	if err != nil {
		handleError(c, err)
		return
	}
	response.JSON(c, http.StatusOK, res)
}

func (h *Handler) UpdateInvoicePayment(c *gin.Context) {
	actor, ok := currentActor(c)
	if !ok {
		return
	}
	var req UpdateInvoicePaymentRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, "INVALID_JSON", "Invalid JSON body")
		return
	}
	res, err := h.service.UpdateInvoicePayment(c.Request.Context(), actor, c.Param("invoice_id"), req)
	if err != nil {
		handleError(c, err)
		return
	}
	response.JSON(c, http.StatusOK, res)
}

func (h *Handler) RectifyInvoice(c *gin.Context) {
	actor, ok := currentActor(c)
	if !ok {
		return
	}
	var req CreateRectificativeRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, "INVALID_JSON", "Invalid JSON body")
		return
	}
	res, err := h.service.RectifyInvoice(c.Request.Context(), actor, c.Param("invoice_id"), req)
	if err != nil {
		handleError(c, err)
		return
	}
	response.JSON(c, http.StatusCreated, res)
}

// --- Athlete self portal ---

func (h *Handler) ListMyInvoices(c *gin.Context) {
	actor, ok := currentActor(c)
	if !ok {
		return
	}
	f := InvoiceFilter{Page: 1, PageSize: 20}
	if y := c.Query("year"); y != "" {
		if parsed, err := strconv.Atoi(y); err == nil {
			f.Year = &parsed
		}
	}
	if v := c.Query("estat_cobrament"); v != "" {
		f.EstatCobrament = &v
	}
	if p, err := strconv.Atoi(c.Query("page")); err == nil {
		f.Page = p
	}
	if ps, err := strconv.Atoi(c.Query("page_size")); err == nil {
		f.PageSize = ps
	}
	res, err := h.service.ListMyInvoices(c.Request.Context(), actor, f)
	if err != nil {
		handleError(c, err)
		return
	}
	response.JSON(c, http.StatusOK, res)
}

func (h *Handler) GetMyInvoice(c *gin.Context) {
	actor, ok := currentActor(c)
	if !ok {
		return
	}
	res, err := h.service.GetMyInvoice(c.Request.Context(), actor, c.Param("invoice_id"))
	if err != nil {
		handleError(c, err)
		return
	}
	response.JSON(c, http.StatusOK, res)
}

// --- Certificates ---

func (h *Handler) ListCertificates(c *gin.Context) {
	actor, ok := currentActor(c)
	if !ok {
		return
	}
	res, err := h.service.ListCertificates(c.Request.Context(), actor)
	if err != nil {
		handleError(c, err)
		return
	}
	response.JSON(c, http.StatusOK, res)
}

func (h *Handler) UploadCertificate(c *gin.Context) {
	actor, ok := currentActor(c)
	if !ok {
		return
	}
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, MaxCertSize+64*1024)
	fileHeader, err := c.FormFile("file")
	if err != nil {
		response.Error(c, http.StatusBadRequest, "INVALID_CERTIFICATE", "Certificate file (.p12/.pfx) is required and must be <= 5 MB")
		return
	}
	if fileHeader.Size > MaxCertSize {
		response.Error(c, http.StatusBadRequest, "INVALID_CERTIFICATE", "Certificate file exceeds 5 MB limit")
		return
	}
	f, err := fileHeader.Open()
	if err != nil {
		response.Error(c, http.StatusBadRequest, "INVALID_CERTIFICATE", "Cannot read uploaded certificate")
		return
	}
	defer func() { _ = f.Close() }()
	data, err := io.ReadAll(io.LimitReader(f, MaxCertSize+1))
	if err != nil || len(data) > MaxCertSize {
		response.Error(c, http.StatusBadRequest, "INVALID_CERTIFICATE", "Certificate file exceeds 5 MB limit")
		return
	}
	password := c.PostForm("password")
	res, err := h.service.UploadCertificate(c.Request.Context(), actor, data, password)
	if err != nil {
		handleError(c, err)
		return
	}
	response.JSON(c, http.StatusCreated, res)
}

func (h *Handler) DeactivateCertificate(c *gin.Context) {
	actor, ok := currentActor(c)
	if !ok {
		return
	}
	var req struct {
		Confirm bool `json:"confirm"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, "INVALID_JSON", "Invalid JSON body")
		return
	}
	res, err := h.service.DeactivateCertificate(c.Request.Context(), actor, c.Param("certificate_id"), req.Confirm)
	if err != nil {
		handleError(c, err)
		return
	}
	response.JSON(c, http.StatusOK, res)
}

func handleError(c *gin.Context, err error) {
	var valErr *ValidationError
	switch {
	case errors.As(err, &valErr):
		response.ErrorWithFields(c, http.StatusBadRequest, "VALIDATION_ERROR", valErr.Message, valErr.Fields)
	case errors.Is(err, ErrInvalidCertificate):
		response.Error(c, http.StatusBadRequest, "INVALID_CERTIFICATE", "Invalid PKCS#12 certificate or password")
	case errors.Is(err, ErrCertificateExpired):
		response.Error(c, http.StatusBadRequest, "CERTIFICATE_EXPIRED", "Certificate is already expired")
	case errors.Is(err, ErrForbidden):
		response.Error(c, http.StatusForbidden, "FORBIDDEN", "Insufficient permissions")
	case errors.Is(err, ErrNotFound):
		response.Error(c, http.StatusNotFound, "NOT_FOUND", "Resource not found")
	case errors.Is(err, ErrTaxNameTaken):
		response.Error(c, http.StatusConflict, "TAX_NAME_TAKEN", "A tax with this name already exists")
	case errors.Is(err, ErrDefaultTaxRequired):
		response.Error(c, http.StatusConflict, "DEFAULT_TAX_REQUIRED", "Another active tax must be set as default first")
	case errors.Is(err, ErrSeriesCodeTaken):
		response.Error(c, http.StatusConflict, "SERIES_CODE_TAKEN", "Series code already exists for this fiscal year")
	case errors.Is(err, ErrSeriesInUse):
		response.Error(c, http.StatusConflict, "SERIES_IN_USE", "Series already has issued invoices")
	case errors.Is(err, ErrConfigIncomplete):
		response.Error(c, http.StatusConflict, "BILLING_CONFIG_INCOMPLETE", "Tenant billing configuration is incomplete")
	case errors.Is(err, ErrClientFiscalIncomplete):
		response.Error(c, http.StatusConflict, "CLIENT_FISCAL_DATA_INCOMPLETE", "Client fiscal data is incomplete")
	case errors.Is(err, ErrInvoiceImmutable):
		response.Error(c, http.StatusConflict, "INVOICE_IMMUTABLE", "Issued invoices are immutable")
	case errors.Is(err, ErrInvoiceNotIssued):
		response.Error(c, http.StatusConflict, "INVOICE_NOT_ISSUED", "Only issued invoices can update payment status")
	case errors.Is(err, ErrInvalidRectification):
		response.Error(c, http.StatusConflict, "INVALID_RECTIFICATION", "Only issued ordinary invoices can be rectified")
	case errors.Is(err, ErrRectificationExceedsTotal):
		response.Error(c, http.StatusConflict, "RECTIFICATION_EXCEEDS_TOTAL", "Rectification exceeds remaining invoice amount")
	case errors.Is(err, ErrDuplicatePeriod):
		response.Error(c, http.StatusConflict, "DUPLICATE_PERIOD", "An ordinary invoice already exists for this client and period")
	case errors.Is(err, ErrEncryptionNotConfigured):
		response.Error(c, http.StatusServiceUnavailable, "ENCRYPTION_NOT_CONFIGURED", "Certificate encryption key is not configured")
	default:
		response.Error(c, http.StatusInternalServerError, "INTERNAL_ERROR", "Internal server error")
	}
}
