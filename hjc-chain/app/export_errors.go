package app

import "errors"

var (
	ErrHJCModulesNotInitialized       = errors.New("HJC modules are not initialized")
	ErrHJCZeroHeightExportUnsupported = errors.New("HJC zero-height export is not supported yet")
)
