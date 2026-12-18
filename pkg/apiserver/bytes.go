package apiserver

import (
	"bytes"
	"encoding/gob"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"mime"
	"strings"
)

// ContentType is a MIME content type used by the API server.
type ContentType string

const (
	// ContentTypeJSON is the default JSON content type.
	ContentTypeJSON ContentType = "application/json"
	// ContentTypeGoGlob is the golang-blob wire content type.
	ContentTypeGoGlob ContentType = "application/go-glob"
	// ContentTypeFormURLEncoded is the URL-encoded form content type.
	ContentTypeFormURLEncoded ContentType = "application/x-www-form-urlencoded"
	// ContentTypeMultipartFormData is the multipart form content type.
	ContentTypeMultipartFormData ContentType = "multipart/form-data"
	// ContentTypeOctetStream is the binary content type.
	ContentTypeOctetStream ContentType = "application/octet-stream"
	// ContentTypeTextPlain is plain text content type.
	ContentTypeTextPlain ContentType = "text/plain"
	// ContentTypeHTML is HTML content type.
	ContentTypeHTML ContentType = "text/html"
	// ContentTypeXML is XML content type.
	ContentTypeXML ContentType = "application/xml"
	// ContentTypeTextXML is the text/xml content type.
	ContentTypeTextXML ContentType = "text/xml"
	// ContentTypeGzip is gzip-compressed content.
	ContentTypeGzip ContentType = "application/gzip"
	// ContentTypeXGzip is an alternate gzip content type.
	ContentTypeXGzip ContentType = "application/x-gzip"
	// ContentTypeTar is tar archive content.
	ContentTypeTar ContentType = "application/x-tar"
	// ContentTypeZip is zip archive content.
	ContentTypeZip ContentType = "application/zip"
	// ContentTypePDF is PDF content.
	ContentTypePDF ContentType = "application/pdf"
	// ContentTypePNG is PNG image content.
	ContentTypePNG ContentType = "image/png"
	// ContentTypeJPEG is JPEG image content.
	ContentTypeJPEG ContentType = "image/jpeg"
)

// ParseContentType converts a string to a normalized ContentType.
func ParseContentType(s string) ContentType {
	s = strings.TrimSpace(s)
	if s == "" {
		return ""
	}
	mediaType, _, err := mime.ParseMediaType(s)
	if err != nil {
		return ContentType(strings.ToLower(s))
	}
	return ContentType(strings.ToLower(mediaType))
}

// Bytes is a content-type-aware payload carried by handlers and requests.
type Bytes struct {
	// ContentType is the MIME type of Data.
	ContentType ContentType
	// Data is the encoded payload.
	Data []byte
}

// IsEmpty reports whether the payload is the zero response value.
func (b Bytes) IsEmpty() bool {
	return b.ContentType == "" && b.Data == nil
}

// DetectContentType detects and returns the payload content type. If the type
// is already set it is normalized and returned. Otherwise it sniffs Data, stores
// the detected type on b, and returns it.
func (b *Bytes) DetectContentType() ContentType {
	if ct := normalizeContentType(b.ContentType); ct != "" {
		b.ContentType = ct
		return ct
	}
	ct := DetectContentType(b.Data)
	b.ContentType = ct
	return ct
}

// DetectContentType detects a supported content type from raw data.
// It only auto-detects types that Bytes can encode/decode.
func DetectContentType(data []byte) ContentType {
	trimmed := bytes.TrimSpace(data)
	if len(trimmed) == 0 {
		return ""
	}

	if (trimmed[0] == '{' || trimmed[0] == '[') && json.Valid(trimmed) {
		return ContentTypeJSON
	}
	return ""
}

// Encode encodes v into b using b.ContentType. If ContentType is empty, JSON
// is used. It returns a codec error, not a server *Error.
func (b *Bytes) Encode(v any) error {
	ct := normalizeContentType(b.ContentType)
	if ct == "" {
		ct = ContentTypeJSON
	}
	switch ct {
	case ContentTypeJSON:
		body, err := json.Marshal(v)
		if err != nil {
			return fmt.Errorf("apiserver: encode json: %w", err)
		}
		b.ContentType = ContentTypeJSON
		b.Data = append(body, '\n')
		return nil
	case ContentTypeGoGlob:
		var buf bytes.Buffer
		if err := gob.NewEncoder(&buf).Encode(v); err != nil {
			return fmt.Errorf("apiserver: encode gob: %w", err)
		}
		b.ContentType = ContentTypeGoGlob
		b.Data = buf.Bytes()
		return nil
	default:
		return fmt.Errorf("apiserver: unsupported content type %q", b.ContentType)
	}
}

// Decode decodes b.Data into dst using b.ContentType. If ContentType is empty,
// it detects the type from Data. It returns a codec error, not a server *Error.
func (b *Bytes) Decode(dst any) error {
	ct := normalizeContentType(b.ContentType)
	if ct == "" {
		ct = DetectContentType(b.Data)
	}
	switch ct {
	case "", ContentTypeJSON:
		return decodeJSONBytes(b.Data, dst)
	case ContentTypeGoGlob:
		dec := gob.NewDecoder(bytes.NewReader(b.Data))
		if err := dec.Decode(dst); err != nil {
			return fmt.Errorf("apiserver: decode gob: %w", err)
		}
		return nil
	default:
		return fmt.Errorf("apiserver: unsupported content type %q", b.ContentType)
	}
}

func decodeJSONBytes(body []byte, dst any) error {
	if len(body) == 0 {
		return errors.New("request body is required")
	}
	decoder := json.NewDecoder(bytes.NewReader(body))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(dst); err != nil {
		return err
	}
	var extra json.RawMessage
	if err := decoder.Decode(&extra); !errors.Is(err, io.EOF) {
		return errors.New("request body must contain a single JSON value")
	}
	return nil
}

func normalizeContentType(v ContentType) ContentType {
	return ParseContentType(string(v))
}

func contentTypeAllowed(contentType ContentType, allowed []ContentType) bool {
	ct := normalizeContentType(contentType)
	for _, a := range allowed {
		if normalizeContentType(a) == ct {
			return true
		}
	}
	return false
}
