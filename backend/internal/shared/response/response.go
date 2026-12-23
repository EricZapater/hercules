package response

import "github.com/gin-gonic/gin"

// ErrorPayload defineix el format estàndard de resposta d'error de l'API.
type ErrorPayload struct {
	Code    string            `json:"code"`
	Message string            `json:"message"`
	Fields  map[string]string `json:"fields,omitempty"`
}

// JSON envia una resposta JSON amb el codi d'estat indicat.
func JSON(c *gin.Context, status int, data any) {
	c.JSON(status, data)
}

// Error envia una resposta d'error controlada sense exposar detalls interns.
func Error(c *gin.Context, status int, code, message string) {
	c.JSON(status, gin.H{
		"error": ErrorPayload{
			Code:    code,
			Message: message,
		},
	})
}

// ErrorWithFields envia una resposta d'error de validació amb detall per camp.
func ErrorWithFields(c *gin.Context, status int, code, message string, fields map[string]string) {
	c.JSON(status, gin.H{
		"error": ErrorPayload{
			Code:    code,
			Message: message,
			Fields:  fields,
		},
	})
}
