// ----------------------------------------------------------------
// Types
// Specific types for Anthropic
//
// Yamil Bracho
// Dic,28, 2026
// ----------------------------------------------------------------
package anthropic

import (
	"context"

	sdk "github.com/anthropics/anthropic-sdk-go/v2"
	"github.com/anthropics/anthropic-sdk-go/v2/option"
)


// messageClient defines the interface for the 
// Anthropic SDK client
type messageClient interface {
	New(
		ctx context.Context,
		params sdk.MessageNewParams,
		opts ...option.RequestOption,
	) (*sdk.Message, error)
}
