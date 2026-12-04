package theme

import _ "embed"

//go:embed sage_tokens_generated.go
var sageTokenSource string

// SageTokenSource returns this build's immutable generated Sage bindings.
// Captures can identify the actual bundled theme without reading a newer checkout.
func SageTokenSource() string {
	return sageTokenSource
}
