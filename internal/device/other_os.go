//go:build !linux && !windows

package device

import "github.com/Tatonq/fitdock/internal/store"

// ListWatches is not supported on this OS; use folder import instead.
func ListWatches() ([]Watch, error) { return nil, nil }

// Pull is not supported on this OS.
func Pull(*store.Store, Watch, func(done, total int)) (Result, error) { return Result{}, ErrNoWatch }
