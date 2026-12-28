package request

import (
	"fmt"

	"github.com/gin-gonic/gin"
)

func BindAndValidate(ctx *gin.Context, target any) error {
	if err := ctx.ShouldBindJSON(target); err != nil {
		return fmt.Errorf("bind request: %w", err)
	}

	if err := requestValidator.Struct(target); err != nil {
		return fmt.Errorf("validate request: %w", err)
	}

	return nil
}
