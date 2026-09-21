package provider

import (
	"errors"
	"fmt"
	"strings"

	"github.com/ogen-go/ogen/ogenerrors"
)

func generatedClientErrorDetail(err error) string {
	if err == nil {
		return ""
	}

	detail := err.Error()
	var decodeErr *ogenerrors.DecodeBodyError
	if !errors.As(err, &decodeErr) {
		return detail
	}

	payload := normalizeDecodePayload(decodeErr.Body)
	if payload == "" {
		return detail
	}

	return fmt.Sprintf("%s\nResponse payload: \n%s\n", detail, payload)
}

func normalizeDecodePayload(body []byte) string {
	payload := strings.TrimSpace(string(body))
	if payload == "" {
		return ""
	}
	return payload
}
