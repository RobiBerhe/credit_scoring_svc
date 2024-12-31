package middleware

import (
	"credit_svc/pkg/exception"
	"os"

	"github.com/gin-gonic/gin"
)

func ErrorHandler() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Next()
		status := 0
		errRes := map[string]interface{}{}
		if len(c.Errors) > 0 {
			for _, err := range c.Errors {
				ex := err.Err.(*exception.Exception)
				status = ex.Status
				errRes["error"] = ex.Message
				if ex.Detail != nil && os.Getenv("RUN_MODE") == "dev" {
					errRes["details"] = ex.Detail.Error()
				}
			}
			c.JSON(status, errRes)
			c.Abort()
		}

	}
}
