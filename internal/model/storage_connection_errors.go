package model

import "errors"

var ErrInvalidStorageConnection = errors.New("invalid storage connection: owner, provider, label, and encrypted credentials are required")
