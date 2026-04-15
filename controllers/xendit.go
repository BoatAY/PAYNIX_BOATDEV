package controllers

import (
	"encoding/json"
	"os"

	models "github.com/IAmJuniorDev/PaymentCenter/models"
	"github.com/valyala/fasthttp"
)

func FVAPaid(ctx *fasthttp.RequestCtx) {
	Json := &models.Json{Complete: false}
	token := string(ctx.Request.Header.Peek("x-callback-token"))
	expectedToken := os.Getenv("GB_PRIME_PAY")
	if token != expectedToken {
		Json.Data = map[string]string{"message": "UnAuthorize!"}
		returnJson(ctx, fasthttp.StatusUnauthorized, *Json)
		return
	}
	model := &models.FVAPaid{}
	if err := json.Unmarshal(ctx.PostBody(), model); err != nil {
		Json.Data = map[string]string{"message": "invalid JSON"}
		returnJson(ctx, fasthttp.StatusBadRequest, *Json)
		return
	}
	Json.Complete = true
	Json.Data = model
	returnJson(ctx, fasthttp.StatusCreated, *Json)
}

func FVACreate(ctx *fasthttp.RequestCtx) {
	Json := &models.Json{Complete: false}
	token := string(ctx.Request.Header.Peek("x-callback-token"))
	expectedToken := os.Getenv("GB_PRIME_PAY")
	if token != expectedToken {
		Json.Data = map[string]string{"message": "UnAuthorize!"}
		returnJson(ctx, fasthttp.StatusUnauthorized, *Json)
		return
	}
	model := &models.FVACreate{}
	if err := json.Unmarshal(ctx.PostBody(), model); err != nil {
		Json.Data = map[string]string{"message": "invalid JSON"}
		returnJson(ctx, fasthttp.StatusBadRequest, *Json)
		return
	}
	Json.Complete = true
	Json.Data = model
	returnJson(ctx, fasthttp.StatusCreated, *Json)
}

func BatchDisbursementSent(ctx *fasthttp.RequestCtx) {
	Json := &models.Json{Complete: false}
	token := string(ctx.Request.Header.Peek("x-callback-token"))
	expectedToken := os.Getenv("GB_PRIME_PAY")
	if token != expectedToken {
		Json.Data = map[string]string{"message": "UnAuthorize!"}
		returnJson(ctx, fasthttp.StatusUnauthorized, *Json)
		return
	}
	model := &models.BatchDisbursementItem{}
	if err := json.Unmarshal(ctx.PostBody(), model); err != nil {
		Json.Data = map[string]string{"message": "invalid JSON"}
		returnJson(ctx, fasthttp.StatusBadRequest, *Json)
		return
	}
	Json.Complete = true
	Json.Data = model
	returnJson(ctx, fasthttp.StatusCreated, *Json)
}

func PayoutV2(ctx *fasthttp.RequestCtx) {
	Json := &models.Json{Complete: false}
	token := string(ctx.Request.Header.Peek("x-callback-token"))
	expectedToken := os.Getenv("GB_PRIME_PAY")
	if token != expectedToken {
		Json.Data = map[string]string{"message": "UnAuthorize!"}
		returnJson(ctx, fasthttp.StatusUnauthorized, *Json)
		return
	}
	model := &models.PayoutWebhook{}
	if err := json.Unmarshal(ctx.PostBody(), model); err != nil {
		Json.Data = map[string]string{"message": "invalid JSON"}
		returnJson(ctx, fasthttp.StatusBadRequest, *Json)
		return
	}
	Json.Complete = true
	Json.Data = model
	returnJson(ctx, fasthttp.StatusCreated, *Json)
}

func PayoutLinks(ctx *fasthttp.RequestCtx) {
	Json := &models.Json{Complete: false}
	token := string(ctx.Request.Header.Peek("x-callback-token"))
	expectedToken := os.Getenv("GB_PRIME_PAY")
	if token != expectedToken {
		Json.Data = map[string]string{"message": "UnAuthorize!"}
		returnJson(ctx, fasthttp.StatusUnauthorized, *Json)
		return
	}
	model := &models.PayoutLinkWebhook{}
	if err := json.Unmarshal(ctx.PostBody(), model); err != nil {
		Json.Data = map[string]string{"message": "invalid JSON"}
		returnJson(ctx, fasthttp.StatusBadRequest, *Json)
		return
	}
	Json.Complete = true
	Json.Data = model
	returnJson(ctx, fasthttp.StatusCreated, *Json)
}

func CardAuthentication(ctx *fasthttp.RequestCtx) {
	Json := &models.Json{Complete: false}
	token := string(ctx.Request.Header.Peek("x-callback-token"))
	expectedToken := os.Getenv("GB_PRIME_PAY")
	if token != expectedToken {
		Json.Data = map[string]string{"message": "UnAuthorize!"}
		returnJson(ctx, fasthttp.StatusUnauthorized, *Json)
		return
	}
	model := &models.CardAuthenticationWebhook{}
	if err := json.Unmarshal(ctx.PostBody(), model); err != nil {
		Json.Data = map[string]string{"message": "invalid JSON"}
		returnJson(ctx, fasthttp.StatusBadRequest, *Json)
		return
	}
	Json.Complete = true
	Json.Data = model
	returnJson(ctx, fasthttp.StatusCreated, *Json)
}

func CardTokenization(ctx *fasthttp.RequestCtx) {
	Json := &models.Json{Complete: false}
	token := string(ctx.Request.Header.Peek("x-callback-token"))
	expectedToken := os.Getenv("GB_PRIME_PAY")
	if token != expectedToken {
		Json.Data = map[string]string{"message": "UnAuthorize!"}
		returnJson(ctx, fasthttp.StatusUnauthorized, *Json)
		return
	}
	model := &models.CardTokenizationWebhook{}
	if err := json.Unmarshal(ctx.PostBody(), model); err != nil {
		Json.Data = map[string]string{"message": "invalid JSON"}
		returnJson(ctx, fasthttp.StatusBadRequest, *Json)
		return
	}
	Json.Complete = true
	Json.Data = model
	returnJson(ctx, fasthttp.StatusCreated, *Json)
}

func DebitLinkedAccountToken(ctx *fasthttp.RequestCtx) {
	Json := &models.Json{Complete: false}
	token := string(ctx.Request.Header.Peek("x-callback-token"))
	expectedToken := os.Getenv("GB_PRIME_PAY")
	if token != expectedToken {
		Json.Data = map[string]string{"message": "UnAuthorize!"}
		returnJson(ctx, fasthttp.StatusUnauthorized, *Json)
		return
	}
	model := &models.LinkedAccountTokenWebhook{}
	if err := json.Unmarshal(ctx.PostBody(), model); err != nil {
		Json.Data = map[string]string{"message": "invalid JSON"}
		returnJson(ctx, fasthttp.StatusBadRequest, *Json)
		return
	}
	Json.Complete = true
	Json.Data = model
	returnJson(ctx, fasthttp.StatusCreated, *Json)
}

func DirectDebitPayment(ctx *fasthttp.RequestCtx) {
	Json := &models.Json{Complete: false}
	token := string(ctx.Request.Header.Peek("x-callback-token"))
	expectedToken := os.Getenv("GB_PRIME_PAY")
	if token != expectedToken {
		Json.Data = map[string]string{"message": "UnAuthorize!"}
		returnJson(ctx, fasthttp.StatusUnauthorized, *Json)
		return
	}
	model := &models.DirectDebitPaymentWebhook{}
	if err := json.Unmarshal(ctx.PostBody(), model); err != nil {
		Json.Data = map[string]string{"message": "invalid JSON"}
		returnJson(ctx, fasthttp.StatusBadRequest, *Json)
		return
	}
	Json.Complete = true
	Json.Data = model
	returnJson(ctx, fasthttp.StatusCreated, *Json)
}
func PaymentMethodExpiry(ctx *fasthttp.RequestCtx) {
	Json := &models.Json{Complete: false}
	token := string(ctx.Request.Header.Peek("x-callback-token"))
	expectedToken := os.Getenv("GB_PRIME_PAY")
	if token != expectedToken {
		Json.Data = map[string]string{"message": "UnAuthorize!"}
		returnJson(ctx, fasthttp.StatusUnauthorized, *Json)
		return
	}
	model := &models.PaymentMethodExpiryWebhook{}
	if err := json.Unmarshal(ctx.PostBody(), model); err != nil {
		Json.Data = map[string]string{"message": "invalid JSON"}
		returnJson(ctx, fasthttp.StatusBadRequest, *Json)
		return
	}
	Json.Complete = true
	Json.Data = model
	returnJson(ctx, fasthttp.StatusCreated, *Json)
}

func InvoicePaid(ctx *fasthttp.RequestCtx) {
	Json := &models.Json{Complete: false}
	token := string(ctx.Request.Header.Peek("x-callback-token"))
	expectedToken := os.Getenv("GB_PRIME_PAY")
	if token != expectedToken {
		Json.Data = map[string]string{"message": "UnAuthorize!"}
		returnJson(ctx, fasthttp.StatusUnauthorized, *Json)
		return
	}
	model := &models.InvoiceWebhook{}
	if err := json.Unmarshal(ctx.PostBody(), model); err != nil {
		Json.Data = map[string]string{"message": "invalid JSON"}
		returnJson(ctx, fasthttp.StatusBadRequest, *Json)
		return
	}
	Json.Complete = true
	Json.Data = model
	returnJson(ctx, fasthttp.StatusCreated, *Json)
}
func ReportCompleted(ctx *fasthttp.RequestCtx) {
	Json := &models.Json{Complete: false}
	token := string(ctx.Request.Header.Peek("x-callback-token"))
	expectedToken := os.Getenv("GB_PRIME_PAY")
	if token != expectedToken {
		Json.Data = map[string]string{"message": "UnAuthorize!"}
		returnJson(ctx, fasthttp.StatusUnauthorized, *Json)
		return
	}
	model := &models.ReportWebhook{}
	if err := json.Unmarshal(ctx.PostBody(), model); err != nil {
		Json.Data = map[string]string{"message": "invalid JSON"}
		returnJson(ctx, fasthttp.StatusBadRequest, *Json)
		return
	}
	Json.Complete = true
	Json.Data = model
	returnJson(ctx, fasthttp.StatusCreated, *Json)
}

func PaymentSucceeded(ctx *fasthttp.RequestCtx) {
	Json := &models.Json{Complete: false}

	token := string(ctx.Request.Header.Peek("x-callback-token"))
	expectedToken := os.Getenv("GB_PRIME_PAY")
	if token != expectedToken {
		Json.Data = map[string]string{"message": "UnAuthorize!"}
		returnJson(ctx, fasthttp.StatusUnauthorized, *Json)
		return
	}

	model := &models.PaymentWebhook{}
	if err := json.Unmarshal(ctx.PostBody(), model); err != nil {
		Json.Data = map[string]string{"message": "invalid JSON"}
		returnJson(ctx, fasthttp.StatusBadRequest, *Json)
		return
	}

	Json.Complete = true
	Json.Data = model
	returnJson(ctx, fasthttp.StatusCreated, *Json)
}

func PaymentAwaitingCapture(ctx *fasthttp.RequestCtx) {
	Json := &models.Json{Complete: false}

	token := string(ctx.Request.Header.Peek("x-callback-token"))
	expectedToken := os.Getenv("GB_PRIME_PAY")
	if token != expectedToken {
		Json.Data = map[string]string{"message": "UnAuthorize!"}
		returnJson(ctx, fasthttp.StatusUnauthorized, *Json)
		return
	}

	model := &models.PaymentWebhook{}
	if err := json.Unmarshal(ctx.PostBody(), model); err != nil {
		Json.Data = map[string]string{"message": "invalid JSON"}
		returnJson(ctx, fasthttp.StatusBadRequest, *Json)
		return
	}

	Json.Complete = true
	Json.Data = model
	returnJson(ctx, fasthttp.StatusCreated, *Json)
}

func PaymentPending(ctx *fasthttp.RequestCtx) {
	Json := &models.Json{Complete: false}

	token := string(ctx.Request.Header.Peek("x-callback-token"))
	expectedToken := os.Getenv("GB_PRIME_PAY")
	if token != expectedToken {
		Json.Data = map[string]string{"message": "UnAuthorize!"}
		returnJson(ctx, fasthttp.StatusUnauthorized, *Json)
		return
	}

	model := &models.PaymentWebhook{}
	if err := json.Unmarshal(ctx.PostBody(), model); err != nil {
		Json.Data = map[string]string{"message": "invalid JSON"}
		returnJson(ctx, fasthttp.StatusBadRequest, *Json)
		return
	}

	Json.Complete = true
	Json.Data = model
	returnJson(ctx, fasthttp.StatusCreated, *Json)
}

func PaymentFailed(ctx *fasthttp.RequestCtx) {
	Json := &models.Json{Complete: false}

	token := string(ctx.Request.Header.Peek("x-callback-token"))
	expectedToken := os.Getenv("GB_PRIME_PAY")
	if token != expectedToken {
		Json.Data = map[string]string{"message": "UnAuthorize!"}
		returnJson(ctx, fasthttp.StatusUnauthorized, *Json)
		return
	}

	model := &models.PaymentWebhook{}
	if err := json.Unmarshal(ctx.PostBody(), model); err != nil {
		Json.Data = map[string]string{"message": "invalid JSON"}
		returnJson(ctx, fasthttp.StatusBadRequest, *Json)
		return
	}

	Json.Complete = true
	Json.Data = model
	returnJson(ctx, fasthttp.StatusCreated, *Json)
}

func CaptureSucceeded(ctx *fasthttp.RequestCtx) {
	Json := &models.Json{Complete: false}
	token := string(ctx.Request.Header.Peek("x-callback-token"))
	expectedToken := os.Getenv("GB_PRIME_PAY")
	if token != expectedToken {
		Json.Data = map[string]string{"message": "UnAuthorize!"}
		returnJson(ctx, fasthttp.StatusUnauthorized, *Json)
		return
	}
	model := &models.CaptureWebhook{}
	if err := json.Unmarshal(ctx.PostBody(), model); err != nil {
		Json.Data = map[string]string{"message": "invalid JSON"}
		returnJson(ctx, fasthttp.StatusBadRequest, *Json)
		return
	}
	Json.Complete = true
	Json.Data = model
	returnJson(ctx, fasthttp.StatusCreated, *Json)
}

func CaptureFailed(ctx *fasthttp.RequestCtx) {
	Json := &models.Json{Complete: false}
	token := string(ctx.Request.Header.Peek("x-callback-token"))
	expectedToken := os.Getenv("GB_PRIME_PAY")
	if token != expectedToken {
		Json.Data = map[string]string{"message": "UnAuthorize!"}
		returnJson(ctx, fasthttp.StatusUnauthorized, *Json)
		return
	}
	model := &models.CaptureWebhook{}
	if err := json.Unmarshal(ctx.PostBody(), model); err != nil {
		Json.Data = map[string]string{"message": "invalid JSON"}
		returnJson(ctx, fasthttp.StatusBadRequest, *Json)
		return
	}
	Json.Complete = true
	Json.Data = model
	returnJson(ctx, fasthttp.StatusCreated, *Json)
}

func RefundWebhookSuccess(ctx *fasthttp.RequestCtx) {
	Json := &models.Json{Complete: false}

	token := string(ctx.Request.Header.Peek("x-callback-token"))
	expectedToken := os.Getenv("GB_PRIME_PAY")

	if token != expectedToken {
		Json.Data = map[string]string{"message": "UnAuthorize!"}
		returnJson(ctx, fasthttp.StatusUnauthorized, *Json)
		return
	}

	model := &models.RefundWebhook{}
	if err := json.Unmarshal(ctx.PostBody(), model); err != nil {
		Json.Data = map[string]string{"message": "invalid JSON"}
		returnJson(ctx, fasthttp.StatusBadRequest, *Json)
		return
	}

	Json.Complete = true
	Json.Data = model
	returnJson(ctx, fasthttp.StatusCreated, *Json)
}

func RefundWebhookFailed(ctx *fasthttp.RequestCtx) {
	Json := &models.Json{Complete: false}
	token := string(ctx.Request.Header.Peek("x-callback-token"))
	expectedToken := os.Getenv("GB_PRIME_PAY")
	if token != expectedToken {
		Json.Data = map[string]string{"message": "UnAuthorize!"}
		returnJson(ctx, fasthttp.StatusUnauthorized, *Json)
		return
	}
	model := &models.RefundWebhook{}
	if err := json.Unmarshal(ctx.PostBody(), model); err != nil {
		Json.Data = map[string]string{"message": "invalid JSON"}
		returnJson(ctx, fasthttp.StatusBadRequest, *Json)
		return
	}
	Json.Complete = true
	Json.Data = model
	returnJson(ctx, fasthttp.StatusCreated, *Json)
}
