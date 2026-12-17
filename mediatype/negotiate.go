package mediatype

import (
	"github.com/gitB3tter/httpkit/internal/syntax"
)

// Negotiate selects the best [Type] from supported for requested according to
// RFC 9110 §12.5.1 q-values, using server order and client header order as
// tiebreakers. It returns the zero [Type] and false when no type is acceptable.
func (supported Types) Negotiate(requested AcceptedRanges) (Type, bool) {

	var matchedType Type
	matchedWeight := syntax.Weight(0)
	matchedClientOrder := len(requested) + 1

supported:
	for _, supportedType := range supported {
		for _, acceptValue := range requested {
			if supportedType.matchedByRange(acceptValue) {
				if acceptValue.weight < matchedWeight {
					continue supported
				}
				// (server preference is to apply) client header order as final tiebreaker
				if acceptValue.weight == matchedWeight && acceptValue.order >= matchedClientOrder {
					continue supported
				}
				matchedType = supportedType
				matchedWeight = acceptValue.weight
				matchedClientOrder = acceptValue.order
				continue supported // all subsequent accept values match w. lower specificity
			}
		}
	}
	if matchedWeight > 0 {
		return matchedType, true
	}
	return Type{}, false
}

// Supports reports whether provided matches any media type in supported,
// checking type, subtype, compatible parameters, and multipart boundary presence.
func (supported Types) Supports(provided Type) bool {
	if provided.Essence() == MultipartForm.Essence() {
		if _, ok := provided.params.Get("boundary"); !ok {
			return false
		}
	}
checkType:
	for _, supportedType := range supported {
		if provided.typ != supportedType.typ ||
			provided.subtype != supportedType.subtype {
			continue
		}

		if supportedType.params == provided.params {
			return true
		}

		// server doesn't restrict params (multipart boundary presence checked above)
		if supportedType.params == "" {
			return true
		}

		for nameProvided, valueProvided := range provided.params.All() {
			if valueSupported, ok := supportedType.params.Get(nameProvided); ok && valueProvided != valueSupported {
				continue checkType
			}
		}
		return true
	}
	return false
}

func (supported Type) matchedByRange(requested acceptedRange) bool {

	if requested.typ == "*" && requested.weight > 0 {
		return true
	}

	if requested.typ != "*" && requested.typ != supported.typ ||
		requested.subtype != "*" && requested.subtype != supported.subtype {
		return false
	}

	if len(requested.params) == 0 {
		return true
	}

	if supported.params == "" {
		return false
	}

	matchedCount := 0
	for name, value := range supported.params.All() {
		if requestedValue, ok := requested.params[name]; ok {
			if requestedValue != value {
				return false
			}
			matchedCount++
		}
	}

	return matchedCount == len(requested.params)
}
