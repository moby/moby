// Package nonrecoverable holds the error credential providers return when retrying a refresh won't help.
package nonrecoverable

import "fmt"

// Failure is a refresh error that won't succeed on retry. Err is the source's error and ActionableMessage
// tells the customer how to fix it, like "run `aws sso login`".
type Failure struct {
	Err               error
	ActionableMessage string
}

func (e *Failure) Error() string {
	if e.Err == nil {
		return e.ActionableMessage
	}
	return fmt.Sprintf("%s: %v", e.ActionableMessage, e.Err)
}

func (e *Failure) Unwrap() error {
	return e.Err
}

// RecoverableWhileValid is a refresh error from a token-backed source (such as SSO) whose token
// failed. The credentials cache treats it as a recoverable failed refresh while it still holds valid
// credentials, keeping them under a backoff, and as a non-recoverable Failure once no valid cached
// credentials remain (missing or expired). Err is the source's error and ActionableMessage tells the
// customer how to fix it, like "run `aws sso login`".
type RecoverableWhileValid struct {
	Err               error
	ActionableMessage string
}

func (e *RecoverableWhileValid) Error() string {
	if e.Err == nil {
		return e.ActionableMessage
	}
	return fmt.Sprintf("%s: %v", e.ActionableMessage, e.Err)
}

func (e *RecoverableWhileValid) Unwrap() error {
	return e.Err
}
