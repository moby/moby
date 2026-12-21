package xml

import (
	"bytes"
	"encoding/xml"
	"io"
	"strings"
)

type protocolError struct {
	Code    string `xml:"Code"`
	Message string `xml:"Message"`
}

// GetProtocolErrorInfo extracts Smithy error details from a query-protocol
// response.
//
// This version of GetProtocolErrorInfo also handles the extraction of the
// modeled error body from the protocol wrapper so the caller can operate on it
// directly.
func GetProtocolErrorInfo(payload []byte) (code, message string, errorBody []byte, err error) {
	code = "UnknownError"
	message = code

	errorBody, err = ExtractElement(payload, "Error")
	if err == io.EOF {
		err = nil
		return
	}
	if err != nil || len(errorBody) == 0 {
		return
	}

	var errinf protocolError
	if err = xml.Unmarshal(errorBody, &errinf); err != nil {
		return
	}

	err = nil
	if len(errinf.Code) > 0 {
		code = errinf.Code
	}
	if len(errinf.Message) > 0 {
		message = errinf.Message
	}
	return
}

// WithRequestID wraps err with the service request ID, and the S3 host ID,
// found in an XML error response payload, if there are any.
//
// Legacy (pre schema serde) clients for the XML-error protocols (restXml,
// awsQuery, ec2Query) used the <RequestId> element of the error body as the
// request ID of the error when the response had no request ID header, and S3
// did the same for <HostId>. These IDs are AWS SDK concepts that smithy-go has
// no place to record, so the protocols hand the values over on the error
// instead: the returned error reports them through ServiceRequestID() and
// ServiceHostID(), the same methods the SDK's error wrappers
// (aws/transport/http ResponseErrorWrapper, and S3's) expose, and the wrappers
// use them when they have no value from a response header.
func WithRequestID(err error, payload []byte) error {
	requestID, hostID := errorIDs(payload)
	if requestID == "" && hostID == "" {
		return err
	}

	return &requestIDError{err: err, requestID: requestID, hostID: hostID}
}

type requestIDError struct {
	err       error
	requestID string
	hostID    string
}

func (e *requestIDError) Error() string { return e.err.Error() }

func (e *requestIDError) Unwrap() error { return e.err }

func (e *requestIDError) ServiceRequestID() string { return e.requestID }

func (e *requestIDError) ServiceHostID() string { return e.hostID }

// errorIDs returns the text of the <RequestId> (<RequestID> for ec2Query) and
// <HostId> children of the root element, which is where the services put
// them.
func errorIDs(payload []byte) (requestID, hostID string) {
	d := xml.NewDecoder(bytes.NewReader(payload))
	depth := 0
	for {
		tok, err := d.Token()
		if err != nil {
			return requestID, hostID
		}

		switch t := tok.(type) {
		case xml.StartElement:
			depth++
			if depth != 2 {
				continue
			}

			var dst *string
			switch {
			case strings.EqualFold(t.Name.Local, "RequestId"):
				dst = &requestID
			case strings.EqualFold(t.Name.Local, "HostId"):
				dst = &hostID
			default:
				continue
			}

			var v string
			if err := d.DecodeElement(&v, &t); err != nil {
				return requestID, hostID
			}
			*dst = strings.TrimSpace(v)
			depth--
		case xml.EndElement:
			depth--
		}
	}
}
