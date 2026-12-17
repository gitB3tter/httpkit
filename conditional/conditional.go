// Package conditional implements RFC 9110 §8.8.3 entity-tags ([WeakETag],
// [StrongETag]) and §13.1 conditional request evaluation ([IfMatch], [IfNoneMatch]).
package conditional

import (
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	"github.com/gitB3tter/httpkit/internal/syntax"
)

// WeakETag is an RFC 9110 §8.8.3 weak entity-tag (W/"...").
type WeakETag string

// String returns the formatted weak ETag header value (W/"...").
func (e WeakETag) String() string { return string(e) }

// StrongETag is an RFC 9110 §8.8.3 strong entity-tag ("...").
type StrongETag string

// String returns the formatted strong ETag header value ("...").
func (e StrongETag) String() string { return string(e) }

// WeakETagFromBytes hashes output into a weak entity-tag.
func WeakETagFromBytes(output []byte) WeakETag {
	hash := sha256.Sum256(output)
	return WeakETag(fmt.Sprintf(`W/"%x"`, hash[:16]))
}

// StrongETagFromValue JSON-encodes and SHA-256 hashes v into a strong entity-tag.
// Encoding is deterministic (map keys are sorted). Only exported fields and
// values implementing [json.Marshaler] or [encoding.TextMarshaler] contribute;
// types with neither encode as {} and therefore do not affect the tag.
func StrongETagFromValue(v any) (StrongETag, error) {
	hash := sha256.New()
	if err := json.NewEncoder(hash).Encode(v); err != nil {
		return "", fmt.Errorf("conditional: encode value for ETag: %w", err)
	}
	return StrongETag(fmt.Sprintf(`"%x"`, hash.Sum(nil))), nil
}

// StrongETagFromBytes SHA-256 hashes b into a strong entity-tag.
func StrongETagFromBytes(b []byte) StrongETag {
	return StrongETag(fmt.Sprintf(`"%x"`, sha256.Sum256(b)))
}

// StrongETagLiteral wraps an already-valid opaque-tag string in quotes as a strong entity-tag.
func StrongETagLiteral(s string) StrongETag {
	return StrongETag(`"` + s + `"`)
}

func normalizeETag(etag string) string {
	return strings.Trim(strings.TrimPrefix(strings.TrimSpace(etag), "W/"), `"`)
}

// IfNoneMatch evaluates an RFC 9110 §13.1.2 If-None-Match header against current
// using weak comparison. It returns true when the client's representation matches
// (i.e. 304 Not Modified for safe methods).
func IfNoneMatch[T WeakETag | StrongETag](headerValues []string, current T) bool {
	serverETagNorm := normalizeETag(string(current))

	for _, header := range headerValues {
		for _, val := range syntax.SplitList(header, ',') {
			if strings.TrimSpace(val) == "*" {
				return true
			}
			if normalizeETag(val) == serverETagNorm {
				return true
			}
		}
	}
	return false
}

var (
	// ErrPreconditionRequired is returned by [IfMatch] when no non-empty If-Match
	// header values were provided (RFC 6585 428 Precondition Required).
	ErrPreconditionRequired = errors.New("conditional: precondition required")
	// ErrPreconditionFailed is returned by [IfMatch] when none of the provided
	// entity-tags strongly match the current [StrongETag] (RFC 9110 412 Precondition Failed).
	ErrPreconditionFailed = errors.New("conditional: precondition failed")
)

// IfMatch evaluates an RFC 9110 §13.1.1 If-Match header against current using
// strong comparison. It returns nil on match, [ErrPreconditionRequired] if no
// non-empty header values were provided (RFC 6585 428), or [ErrPreconditionFailed]
// otherwise (412).
func IfMatch(headerValues []string, current StrongETag) error {
	serverETagNorm := normalizeETag(string(current))
	hasValue := false

	for _, header := range headerValues {
		if strings.TrimSpace(header) == "" {
			continue
		}
		hasValue = true
		for _, rawVal := range syntax.SplitList(header, ',') {
			val := strings.TrimSpace(rawVal)
			if val == "" {
				continue
			}
			if val == "*" {
				return nil
			}
			if strings.HasPrefix(val, "W/") {
				continue
			}
			if normalizeETag(val) == serverETagNorm {
				return nil
			}
		}
	}

	if !hasValue {
		return ErrPreconditionRequired
	}
	return ErrPreconditionFailed
}
