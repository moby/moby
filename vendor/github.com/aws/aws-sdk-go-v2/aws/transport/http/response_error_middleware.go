package http

import (
	"context"
	"errors"

	awsmiddleware "github.com/aws/aws-sdk-go-v2/aws/middleware"
	"github.com/aws/smithy-go/middleware"
	smithyhttp "github.com/aws/smithy-go/transport/http"
)

// AddResponseErrorMiddleware adds response error wrapper middleware
func AddResponseErrorMiddleware(stack *middleware.Stack) error {
	// add error wrapper middleware before request id retriever middleware so that it can wrap the error response
	// returned by operation deserializers
	return stack.Deserialize.Insert(&ResponseErrorWrapper{}, "RequestIDRetriever", middleware.Before)
}

// ResponseErrorWrapper wraps operation errors with ResponseError.
type ResponseErrorWrapper struct {
}

// ID returns the middleware identifier
func (m *ResponseErrorWrapper) ID() string {
	return "ResponseErrorWrapper"
}

// HandleDeserialize wraps the stack error with smithyhttp.ResponseError.
func (m *ResponseErrorWrapper) HandleDeserialize(ctx context.Context, in middleware.DeserializeInput, next middleware.DeserializeHandler) (
	out middleware.DeserializeOutput, metadata middleware.Metadata, err error,
) {
	out, metadata, err = next.HandleDeserialize(ctx, in)
	if err == nil {
		// Nothing to do when there is no error.
		return out, metadata, err
	}

	resp, ok := out.RawResponse.(*smithyhttp.Response)
	if !ok {
		// No raw response to wrap with.
		return out, metadata, err
	}

	// look for request id in metadata
	reqID, _ := awsmiddleware.GetRequestIDMetadata(metadata)
	if len(reqID) == 0 {
		reqID = requestIDFromError(err)
	}

	// Wrap the returned smithy error with the request id retrieved from the metadata
	err = &ResponseError{
		ResponseError: &smithyhttp.ResponseError{
			Response: resp,
			Err:      err,
		},
		RequestID: reqID,
	}

	return out, metadata, err
}

// requestIDFromError returns the request ID that the protocol reported on
// the error, or an empty string if it didn't report one.
//
// Services using the restXml, awsQuery or ec2Query protocols return the
// request ID in the error body as well as in a header. Before schema serde,
// the generated error deserializers recorded the body value in the request ID
// metadata, which covers responses that have no request ID header. The
// schema serde protocols in smithy-go can't record SDK metadata, so they
// report the body value on the error through ServiceRequestID(). A value from
// the header, set by [awsmiddleware.RequestIDRetriever], takes precedence.
func requestIDFromError(err error) string {
	var re interface{ ServiceRequestID() string }
	if errors.As(err, &re) {
		return re.ServiceRequestID()
	}
	return ""
}
