package loggy

import (
	"errors"
	"fmt"
)

type ErTp string
type AppErr struct {
	Type    ErTp
	Message string
	Origin  error
}

func New(tp ErTp, err error) AppErr {
	return AppErr{
		Type:   tp,
		Origin: err,
	}
}

func (e AppErr) Error() string {
	res := ""

	if e.Type != "" {
		res += fmt.Sprintf("type: %s | ", e.Type)
	}
	if e.Message != "" {
		res += fmt.Sprintf("message: %s | ", e.Message)
	}

	if e.Origin != nil {
		res += fmt.Sprintf("origin: %v", e.Origin.Error())
	}

	return res
}

func (e AppErr) Unwrap() error {
	return e.Origin
}

const (
	ErrInvalidInput ErTp = "invalid_input"
	ErrNotFound     ErTp = "notFound"
	ErrPermission   ErTp = "permission"
	ErrUnavailable  ErTp = "unavailable"
	ErrRateLimited  ErTp = "rateLimited"
	ErrCanceled     ErTp = "canceled"
	ErrInternal     ErTp = "internal"

	ErrUnauthorized ErTp = "unauthorized"
	ErrForbidden    ErTp = "forbidden"
	ErrInvalidToken ErTp = "invalidToken"
	ErrExpiredToken ErTp = "expiredToken"

	ErrBadRequest           ErTp = "badRequest"
	ErrValidationFailedErTp      = "validationFailed"
	ErrConflict             ErTp = "conflict"
	ErrPayloadTooLarge      ErTp = "payloadTooLarge"
	ErrTimeout              ErTp = "timeout"
	ErrExternalApi          ErTp = "externalApiFailed"
	ErrWsHandshake          ErTp = "wsHandshakeFailed"
	ErrWsClosed             ErTp = "wsClosed"

	ErrInternalServer ErTp = "internalServer"
	ErrNotImplemented ErTp = "notImplemented"
	ErrFileIO         ErTp = "fileSystemError"
	ErrUnexpected     ErTp = "unexpectedError"

	// network
	ErrHttpDoError   ErTp = "httpDoError"
	ErrRedirectError ErTp = "redirectError"
	ErrNetworkConn   ErTp = "networkConn"
	ErrDNSResolution ErTp = "dnsResolution"
	ErrConnRefused   ErTp = "connRefused"
	ErrConnReset     ErTp = "connReset"
	ErrConnTimeout   ErTp = "connTimeout"
	ErrTLSShake      ErTp = "tlsShake"
	ErrHTTPProtocol  ErTp = "httpProtocol"
)

func ErsContains(ers []ErTp, target error) (bool, ErTp) {
	if rec, ok := errors.AsType[AppErr](target); ok {
		for _, tp := range ers {
			if tp == rec.Type {
				return true, rec.Type
			}
		}
	}
	return false, ""
}
