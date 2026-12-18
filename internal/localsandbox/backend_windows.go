//go:build windows

package localsandbox

import (
	"github.com/085410/lorepier/internal/localsandbox/core"
	"github.com/085410/lorepier/internal/localsandbox/winhost"
)

func NewBackend() (core.Backend, error) { return winhost.New() }
