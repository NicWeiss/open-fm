package scrobbler

import (
	"bytes"
	"encoding/json"
	"encoding/xml"
	"net/http"
	"sort"
	"strconv"

	"github.com/gin-gonic/gin"
)

// O is a json object which keeps the order of the keys: the answers are also
// rendered as XML (the default format of the last.fm API), where the order of
// the elements is visible.
//
// The XML follows the last.fm conventions:
//
//	{"#text": "x", "a": "1"}  -> <name a="1">x</name>
//	{"@attr": {"a": "1"}, ...} -> attributes of the parent element
//	{"track": [...]}          -> repeated <track> elements
type O []KV

type KV struct {
	Key   string
	Value any
}

func (o O) MarshalJSON() ([]byte, error) {
	var buffer bytes.Buffer
	buffer.WriteByte('{')

	for i, kv := range o {
		if i > 0 {
			buffer.WriteByte(',')
		}

		key, err := json.Marshal(kv.Key)
		if err != nil {
			return nil, err
		}
		value, err := json.Marshal(kv.Value)
		if err != nil {
			return nil, err
		}

		buffer.Write(key)
		buffer.WriteByte(':')
		buffer.Write(value)
	}

	buffer.WriteByte('}')
	return buffer.Bytes(), nil
}

func (o O) get(key string) (any, bool) {
	for _, kv := range o {
		if kv.Key == key {
			return kv.Value, true
		}
	}

	return nil, false
}

func scalar(value any) (string, bool) {
	switch v := value.(type) {
	case string:
		return v, true
	case int:
		return strconv.Itoa(v), true
	case int64:
		return strconv.FormatInt(v, 10), true
	case bool:
		if v {
			return "1", true
		}
		return "0", true
	case nil:
		return "", true
	}

	return "", false
}

func writeAttrs(buffer *bytes.Buffer, attrs O) {
	for _, kv := range attrs {
		if value, ok := scalar(kv.Value); ok {
			buffer.WriteString(" " + kv.Key + `="`)
			xml.EscapeText(buffer, []byte(value))
			buffer.WriteByte('"')
		}
	}
}

func writeXml(buffer *bytes.Buffer, name string, value any) {
	switch v := value.(type) {
	case []O:
		for _, item := range v {
			writeXml(buffer, name, item)
		}
		return
	case []any:
		for _, item := range v {
			writeXml(buffer, name, item)
		}
		return
	case O:
		buffer.WriteString("<" + name)

		if attrs, ok := v.get("@attr"); ok {
			if attrsObject, ok := attrs.(O); ok {
				writeAttrs(buffer, attrsObject)
			}
		}

		text, hasText := v.get("#text")
		if hasText {
			// the other scalar fields are the attributes
			for _, kv := range v {
				if kv.Key == "#text" || kv.Key == "@attr" {
					continue
				}
				writeAttrs(buffer, O{kv})
			}
			buffer.WriteByte('>')
			value, _ := scalar(text)
			xml.EscapeText(buffer, []byte(value))
			buffer.WriteString("</" + name + ">")
			return
		}

		buffer.WriteByte('>')
		for _, kv := range v {
			if kv.Key == "@attr" {
				continue
			}
			writeXml(buffer, kv.Key, kv.Value)
		}
		buffer.WriteString("</" + name + ">")
		return
	}

	text, _ := scalar(value)
	buffer.WriteString("<" + name + ">")
	xml.EscapeText(buffer, []byte(text))
	buffer.WriteString("</" + name + ">")
}

func isJson(c *gin.Context) bool {
	return c.Request.Form.Get("format") == "json"
}

// sendOk answers with the payload (an object of one root element).
func sendOk(c *gin.Context, payload O) {
	if isJson(c) {
		c.Render(http.StatusOK, jsonRender{payload})
		return
	}

	var buffer bytes.Buffer
	buffer.WriteString(`<?xml version="1.0" encoding="UTF-8"?>` + "\n" + `<lfm status="ok">`)
	for _, kv := range payload {
		writeXml(&buffer, kv.Key, kv.Value)
	}
	buffer.WriteString("</lfm>\n")

	c.Data(http.StatusOK, "text/xml; charset=utf-8", buffer.Bytes())
}

// Error codes of the last.fm API.
const (
	ErrInvalidService    = 2
	ErrInvalidMethod     = 3
	ErrAuthFailed        = 4
	ErrInvalidFormat     = 5
	ErrInvalidParams     = 6
	ErrInvalidResource   = 7
	ErrOperationFailed   = 8
	ErrInvalidSessionKey = 9
	ErrInvalidApiKey     = 10
	ErrUnauthorizedToken = 14
	ErrTokenExpired      = 15
	ErrTemporary         = 16
)

func errorStatus(code int) int {
	switch code {
	case ErrAuthFailed, ErrInvalidSessionKey, ErrInvalidApiKey, ErrUnauthorizedToken, ErrTokenExpired:
		return http.StatusForbidden
	case ErrTemporary, ErrOperationFailed:
		return http.StatusServiceUnavailable
	}

	return http.StatusBadRequest
}

func sendError(c *gin.Context, code int, message string) {
	if isJson(c) {
		c.Render(errorStatus(code), jsonRender{O{{"error", code}, {"message", message}}})
		c.Abort()
		return
	}

	var buffer bytes.Buffer
	buffer.WriteString(`<?xml version="1.0" encoding="UTF-8"?>` + "\n" + `<lfm status="failed"><error code="` + strconv.Itoa(code) + `">`)
	xml.EscapeText(&buffer, []byte(message))
	buffer.WriteString("</error></lfm>\n")

	c.Data(errorStatus(code), "text/xml; charset=utf-8", buffer.Bytes())
	c.Abort()
}

type jsonRender struct {
	data any
}

func (r jsonRender) Render(w http.ResponseWriter) error {
	r.WriteContentType(w)
	body, err := json.Marshal(r.data)
	if err != nil {
		return err
	}
	_, err = w.Write(body)
	return err
}

func (r jsonRender) WriteContentType(w http.ResponseWriter) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
}

// indexes returns the sorted indexes of the array params like artist[3].
func indexes(form map[string][]string, name string) []int {
	result := make([]int, 0)
	prefix := name + "["

	for key := range form {
		if len(key) > len(prefix)+1 && key[:len(prefix)] == prefix && key[len(key)-1] == ']' {
			if index, err := strconv.Atoi(key[len(prefix) : len(key)-1]); err == nil && index >= 0 {
				result = append(result, index)
			}
		}
	}

	sort.Ints(result)
	return result
}
